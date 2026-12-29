package connectors

// The aws-cur2 reader and the reconciliation of the gateway's journal against
// the AWS bill (invariant 115).
//
// A gateway door whose upstream is Amazon Bedrock (the gateway-bedrock folder)
// records every call with the agent that made it. AWS bills the same calls in
// CUR 2.0, a day per usage type, and knows the caller only as an IAM
// principal. This reader puts the two side by side, per agent, model and
// region, and names the doors the journal's calls went through, so money AWS
// billed that no door saw (an agent calling Bedrock directly, a key used
// outside the gateway) is a row of its own, and so is money the bill has not
// reached yet.
//
// WHAT THE BILL IS, read 2026-12-09 from AWS's own pages:
//
//   - https://docs.aws.amazon.com/cur/latest/userguide/table-dictionary-cur2.html:
//     the INCLUDE_IAM_PRINCIPAL_DATA configuration "adds the
//     line_item_iam_principal column", the ARN of the caller of a Bedrock
//     inference request, with data from 2026-04-08; activated IAM principal
//     tags "appear in the tags column with the iamPrincipal/ prefix".
//   - https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-iam-principal-tracking.html:
//     principal tags and session tags both appear with the iamPrincipal/
//     prefix, a session tag overriding a principal tag of the same key; the
//     granularity is "per usage type per day", never per request.
//   - https://docs.aws.amazon.com/cur/latest/userguide/dataexports-migrate.html:
//     a CUR 2.0 export is written as ZIP, GZIP or Parquet. This reader reads
//     the GZIP (gzipped CSV) and plain CSV forms. Parquet would need a
//     dependency this module does not carry; a Parquet file in the folder is
//     named in the sentence, never read.
//
// WHAT THOSE PAGES DO NOT SAY, and so what is @claude here: the snake_case
// names of the line item columns (line_item_usage_start_date and the rest,
// the CUR 2.0 forms of the legacy lineItem/... names), how a map column is
// written in the CSV form (read here as a JSON object, and anything else is
// refused by name), and how a Bedrock row names its model (read here from
// line_item_resource_id when it is a model ARN, otherwise the usage type is
// kept as written and a model_map setting joins it to the gateway's name). A
// column this reader asks for that an export does not carry refuses the file
// by name, so a wrong guess is loud, never a silent zero.
//
// WHO THE AGENT IS on the bill's side: the iamPrincipal/<agent_tag> tag when
// the row carries it (default key "agent", the session tag a launcher sets to
// the same agent id the gateway's x-fuse-agent-id carries); otherwise the role
// of line_item_iam_principal, named by the role_agents setting when it maps
// that role to an agent, or as "role:<name>" when it does not; otherwise no
// agent. A row is never dropped for having no agent.
//
// The bill is a check on the journal, never a second copy of the same money:
// nothing here writes charges, exactly as the provider-usage readers do not
// (invariant 80). The folder is the bill as delivered: every import replaces
// the stored bill with what the folder holds now, all or nothing.

import (
	"compress/gzip"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/plainname"
)

const awsCURID = "aws-cur2"

// curSchema holds the bill's rows, one per CUR 2.0 line this reader kept.
// tag_agent and role are kept apart rather than resolved into one agent at
// import, so changing role_agents or model_map changes the reconciliation
// without reading the folder again.
const curSchema = `
CREATE TABLE IF NOT EXISTS cur_lines(
  connector TEXT NOT NULL, file TEXT NOT NULL, row_no INTEGER NOT NULL,
  day TEXT NOT NULL, usage_start TEXT NOT NULL, usage_end TEXT NOT NULL,
  product_code TEXT NOT NULL, usage_type TEXT NOT NULL, line_type TEXT NOT NULL,
  cost_microusd INTEGER NOT NULL, region TEXT NOT NULL,
  tag_agent TEXT NOT NULL, role TEXT NOT NULL, bill_model TEXT NOT NULL,
  PRIMARY KEY (connector, file, row_no));
CREATE INDEX IF NOT EXISTS cur_lines_day ON cur_lines(connector, day);
`

var requiredCURColumns = []string{
	"line_item_usage_start_date", "line_item_usage_end_date", "line_item_product_code",
	"line_item_usage_type", "line_item_line_item_type", "line_item_unblended_cost",
	"line_item_currency_code", "product_region_code",
}

const (
	curMaxSpan        = 32 * 24 * time.Hour // a monthly line is the longest CUR writes
	curMaxNameBytes   = 256
	curMaxArnBytes    = 2048
	curMaxRegionBytes = 64
)

// How a bill row's agent was found, as the page prints it.
const (
	AgentByTag        = "IAM principal tag"
	AgentByMappedRole = "role, mapped"
	AgentByRole       = "role"
	AgentByNothing    = "none"
)

// StatusNotBilledYet is a journal row the bill has not reached: the bill holds
// nothing for it and its first call is after the last hour the bill covers.
const StatusNotBilledYet = "not billed yet"

var curRegionRe = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

// curUsageTypes are the line item types that are usage an agent made: on
// demand, discounted, and covered by a Savings Plan (whose unblended cost is
// the on-demand figure). Every other type (a credit, tax, a fee) is kept apart.
var curUsageTypes = map[string]bool{"Usage": true, "DiscountedUsage": true, "SavingsPlanCoveredUsage": true}

const curUsageTypesSQL = `('Usage','DiscountedUsage','SavingsPlanCoveredUsage')`

type curConfig struct {
	path          string
	doors         map[string]string // door -> region ("" when not stated)
	doorOrder     []string
	agentTag      string
	roleAgents    map[string]string
	modelMap      map[string]string
	products      map[string]bool
	defaultProd   bool
	tolCents      int64
	tolBP         int64
	maxFile       int64
	maxUnpacked   int64
	maxUnpackedMB int64
}

// pairs reads "key=value;key=value". Both sides are required and trimmed; a
// key named twice is refused, because which value was meant cannot be told.
func pairs(cfg map[string]string, name string) (map[string]string, error) {
	out := map[string]string{}
	raw := strings.TrimSpace(cfg[name])
	if raw == "" {
		return out, nil
	}
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" || v == "" {
			return nil, fmt.Errorf("%s: %q is not key=value", name, truncateForMessage(part))
		}
		if why := plainname.Check(name, v, curMaxNameBytes); why != "" {
			return nil, errors.New(why)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("%s names %q twice", name, truncateForMessage(k))
		}
		out[k] = v
	}
	return out, nil
}

func parseCURConfig(cfg map[string]string) (curConfig, error) {
	c := curConfig{path: strings.TrimSpace(cfg["path"]), doors: map[string]string{},
		agentTag: strings.TrimSpace(cfg["agent_tag"]), products: map[string]bool{}}
	if c.agentTag == "" {
		c.agentTag = "agent"
	}
	if why := plainname.Check("agent_tag", c.agentTag, 128); why != "" {
		return c, errors.New(why)
	}
	doors := strings.TrimSpace(cfg["gateway_doors"])
	if doors == "" {
		doors = DoorBedrock
	}
	for _, part := range strings.Split(doors, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		door, region, _ := strings.Cut(part, "=")
		door, region = strings.TrimSpace(door), strings.TrimSpace(region)
		switch door {
		case DoorMain, DoorOpenAI, DoorBedrock:
		default:
			return c, fmt.Errorf("gateway_doors: %q is not a door this console reads (%s, %s or %s)",
				truncateForMessage(door), DoorMain, DoorOpenAI, DoorBedrock)
		}
		if region != "" && !curRegionRe.MatchString(region) {
			return c, fmt.Errorf("gateway_doors: %q is not a region name", truncateForMessage(region))
		}
		if _, dup := c.doors[door]; dup {
			return c, fmt.Errorf("gateway_doors names %s twice", door)
		}
		c.doors[door] = region
		c.doorOrder = append(c.doorOrder, door)
	}
	if len(c.doors) == 0 {
		return c, errors.New("gateway_doors names no door")
	}
	var err error
	if c.roleAgents, err = pairs(cfg, "role_agents"); err != nil {
		return c, err
	}
	if c.modelMap, err = pairs(cfg, "model_map"); err != nil {
		return c, err
	}
	prods, err := settingList(cfg, "product_codes", []string{"AmazonBedrock"})
	if err != nil {
		return c, err
	}
	for _, p := range prods {
		c.products[p] = true
	}
	c.defaultProd = len(prods) == 1 && prods[0] == "AmazonBedrock"
	if c.tolCents, err = intSetting(cfg, "tolerance_cents", DefaultToleranceCents, 0, 1_000_000); err != nil {
		return c, err
	}
	if c.tolBP, err = intSetting(cfg, "tolerance_bp", DefaultToleranceBP, 0, 10_000); err != nil {
		return c, err
	}
	mb, err := settingMB(cfg, "max_file_mb", 4096)
	if err != nil {
		return c, err
	}
	c.maxFile = mb << 20
	if c.maxUnpackedMB, err = settingMB(cfg, "max_unpacked_mb", 20480); err != nil {
		return c, err
	}
	c.maxUnpacked = c.maxUnpackedMB << 20
	return c, nil
}

// intSetting reads a whole number in [lo, hi], or def when the setting is
// empty. Words are refused, never read as no limit.
func intSetting(cfg map[string]string, key string, def, lo, hi int64) (int64, error) {
	raw := strings.TrimSpace(cfg[key])
	if raw == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < lo || n > hi {
		return 0, fmt.Errorf("%s is %q; it is a whole number from %d to %d", key, truncateForMessage(raw), lo, hi)
	}
	return n, nil
}

// billLine is one bill row as it is stored.
type billLine struct {
	file                      string
	rowNo                     int
	day, start, end           string
	product, usageType, ltype string
	cost                      money.Micros
	region, tagAgent, role    string
	model                     string
}

type curRead struct {
	lines         []billLine
	files         int
	notRead       int // Parquet, zip, links: counted, never opened
	otherProducts int
	usage         money.Micros
	byType        map[string]money.Micros
}

func awsCURReader(db *sql.DB, cfg map[string]string, opt ImportOptions) (string, error) {
	conf, err := parseCURConfig(cfg)
	if err != nil {
		return "", fmt.Errorf("the connector's settings: %w", err)
	}
	if conf.path == "" {
		return "", errors.New("no folder is configured; set the path and save before importing")
	}
	read, err := readCURFolder(conf)
	if err != nil {
		return "", err
	}
	if !opt.DryRun {
		if err := writeCURLines(db, read.lines); err != nil {
			return "", err
		}
	}
	return read.sentence(conf, opt.DryRun), nil
}

func writeCURLines(db *sql.DB, lines []billLine) error {
	if _, err := db.Exec(curSchema); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM cur_lines WHERE connector=?`, awsCURID); err != nil {
		return err
	}
	ins, err := tx.Prepare(`INSERT INTO cur_lines(connector,file,row_no,day,usage_start,usage_end,
		product_code,usage_type,line_type,cost_microusd,region,tag_agent,role,bill_model)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer ins.Close()
	for _, l := range lines {
		if _, err := ins.Exec(awsCURID, l.file, l.rowNo, l.day, l.start, l.end, l.product, l.usageType,
			l.ltype, int64(l.cost), l.region, l.tagAgent, l.role, l.model); err != nil {
			return fmt.Errorf("storing %s row %d: %w", l.file, l.rowNo, err)
		}
	}
	return tx.Commit()
}

func readCURFolder(conf curConfig) (*curRead, error) {
	files, notRead, err := cloudFocusFiles(conf.path)
	if err != nil {
		return nil, err
	}
	out := &curRead{notRead: notRead, byType: map[string]money.Micros{}}
	// A line identical in every field in two files is one month delivered
	// twice (two export runs, or a sync that kept an old version), and read
	// together they would count it twice. Within one file it is left alone.
	seen := map[string]string{}
	for _, f := range files {
		from := len(out.lines)
		if f.size > conf.maxFile {
			return nil, fmt.Errorf("%s is %d bytes, over the max_file_mb limit", f.rel, f.size)
		}
		if err := readCURFile(conf, f, out); err != nil {
			return nil, fmt.Errorf("%s: %w", f.rel, err)
		}
		mine := map[string]bool{}
		for _, l := range out.lines[from:] {
			id := strings.Join([]string{l.start, l.end, l.product, l.usageType, l.ltype,
				strconv.FormatInt(int64(l.cost), 10), l.region, l.tagAgent, l.role, l.model}, "\x00")
			if other, ok := seen[id]; ok && !mine[id] {
				return nil, fmt.Errorf("%s row %d is the same bill line as one in %s: two deliveries of one "+
					"period (two export runs, or a sync that kept an old version) would count it twice; keep "+
					"one delivery per period in the folder", l.file, l.rowNo, other)
			}
			seen[id], mine[id] = f.rel, true
		}
		out.files++
	}
	return out, nil
}

func readCURFile(conf curConfig, f cloudFile, out *curRead) error {
	fh, err := os.Open(f.abs)
	if err != nil {
		return err
	}
	defer fh.Close()
	var r io.Reader = fh
	if strings.HasSuffix(strings.ToLower(f.abs), ".gz") {
		gz, err := gzip.NewReader(fh)
		if err != nil {
			return fmt.Errorf("not a valid gzip file: %w", err)
		}
		defer gz.Close()
		r = gz
	}
	capped := &capReader{r: r, left: conf.maxUnpacked, err: fmt.Errorf(
		"unpacked size is over the %d MB limit (max_unpacked_mb)", conf.maxUnpackedMB)}
	rec := &recordReader{r: capped, max: cloudMaxRecordBytes}
	cr := csv.NewReader(rec)
	cr.FieldsPerRecord = -1

	rec.reset()
	header, err := cr.Read()
	if err != nil {
		return fmt.Errorf("reading the header: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		if i == 0 {
			h = strings.TrimPrefix(h, "\ufeff")
		}
		h = strings.TrimSpace(h)
		if _, dup := col[h]; dup && h != "" {
			return fmt.Errorf("column %s appears twice in the header", h)
		}
		col[h] = i
	}
	var missing []string
	for _, want := range requiredCURColumns {
		if _, ok := col[want]; !ok {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required CUR 2.0 column(s): %s", strings.Join(missing, ", "))
	}
	opt := func(fields []string, name string) string {
		if i, ok := col[name]; ok {
			return strings.TrimSpace(fields[i])
		}
		return ""
	}
	tagsName := "tags"
	if _, ok := col[tagsName]; !ok {
		tagsName = "resource_tags"
	}

	rowNo := 0
	for {
		rec.reset()
		fields, err := cr.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("after row %d: %w", rowNo, err)
		}
		rowNo++
		if len(fields) != len(header) {
			return fmt.Errorf("row %d: %d fields, the header has %d", rowNo, len(fields), len(header))
		}
		product := opt(fields, "line_item_product_code")
		if !conf.products[product] {
			out.otherProducts++
			continue
		}
		l, err := parseCURRow(conf, fields, opt, tagsName)
		if err != nil {
			return fmt.Errorf("row %d: %w", rowNo, err)
		}
		l.file, l.rowNo, l.product = f.rel, rowNo, product
		var ok bool
		if curUsageTypes[l.ltype] {
			s, ok1 := addMicros(int64(out.usage), int64(l.cost))
			out.usage, ok = money.Micros(s), ok1
		} else {
			s, ok1 := addMicros(int64(out.byType[l.ltype]), int64(l.cost))
			out.byType[l.ltype], ok = money.Micros(s), ok1
		}
		if !ok {
			return fmt.Errorf("row %d: the bill's total adds up past what 64 bits can hold", rowNo)
		}
		out.lines = append(out.lines, l)
	}
}

// parseCURTime reads a CUR timestamp: RFC 3339 (a fraction of a second is
// allowed) or the space-separated form a query engine writes, in UTC.
func parseCURTime(name, v string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, v); err == nil {
			t = t.UTC()
			if t.Year() < usageFirstYear || t.Year() > usageLastYear {
				return time.Time{}, fmt.Errorf("%s %q is outside %d to %d", name, truncateForMessage(v), usageFirstYear, usageLastYear)
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("%s %q is not a time", name, truncateForMessage(v))
}

func parseCURRow(conf curConfig, fields []string, opt func([]string, string) string, tagsName string) (billLine, error) {
	var l billLine
	start, err := parseCURTime("line_item_usage_start_date", opt(fields, "line_item_usage_start_date"))
	if err != nil {
		return l, err
	}
	end, err := parseCURTime("line_item_usage_end_date", opt(fields, "line_item_usage_end_date"))
	if err != nil {
		return l, err
	}
	if end.Before(start) || end.Sub(start) > curMaxSpan {
		return l, fmt.Errorf("line_item_usage_end_date %s is before the start or more than %d days after it",
			end.Format(time.RFC3339), int(curMaxSpan.Hours()/24))
	}
	l.start, l.end, l.day = start.Format(time.RFC3339), end.Format(time.RFC3339), start.Format("2006-01-02")

	if cur := opt(fields, "line_item_currency_code"); cur != "USD" {
		return l, fmt.Errorf("line_item_currency_code is %s; this reader reads USD only", truncateForMessage(cur))
	}
	cost, err := parseFocusDecimal(opt(fields, "line_item_unblended_cost"))
	if err != nil {
		return l, fmt.Errorf("line_item_unblended_cost %q: %v", truncateForMessage(opt(fields, "line_item_unblended_cost")), err)
	}
	l.cost = cost
	for _, c := range []struct {
		name string
		max  int
		dst  *string
	}{
		{"line_item_usage_type", curMaxNameBytes, &l.usageType},
		{"line_item_line_item_type", 64, &l.ltype},
		{"product_region_code", curMaxRegionBytes, &l.region},
	} {
		v := opt(fields, c.name)
		if why := plainname.Check(c.name, v, c.max); why != "" {
			return l, errors.New(why)
		}
		*c.dst = v
	}
	if l.ltype == "" {
		return l, errors.New("line_item_line_item_type is empty")
	}

	resource := opt(fields, "line_item_resource_id")
	if why := plainname.Check("line_item_resource_id", resource, curMaxArnBytes); why != "" {
		return l, errors.New(why)
	}
	l.model = billModel(resource, l.usageType)

	principal := opt(fields, "line_item_iam_principal")
	if why := plainname.Check("line_item_iam_principal", principal, curMaxArnBytes); why != "" {
		return l, errors.New(why)
	}
	if principal != "" {
		if l.role, err = principalName(principal); err != nil {
			return l, err
		}
	}
	if l.tagAgent, err = agentFromTags(opt(fields, tagsName), "iamPrincipal/"+conf.agentTag); err != nil {
		return l, err
	}
	return l, nil
}

// billModel is the model a bill row names: the last part of a model ARN in
// the resource id, otherwise the usage type as written.
func billModel(resource, usageType string) string {
	for _, marker := range []string{"foundation-model/", "inference-profile/", "imported-model/",
		"provisioned-model/", "custom-model/"} {
		if i := strings.LastIndex(resource, marker); i >= 0 {
			if m := resource[i+len(marker):]; m != "" {
				return m
			}
		}
	}
	return usageType
}

// principalName reads the caller out of an IAM principal ARN: the role of an
// assumed-role session or a role, "user:<name>" for a user, and
// "principal:<arn>" for any other shape, which is kept as written.
func principalName(arn string) (string, error) {
	parts := strings.SplitN(arn, ":", 6)
	if len(parts) != 6 || parts[0] != "arn" {
		return "", fmt.Errorf("line_item_iam_principal %q is not an ARN", truncateForMessage(arn))
	}
	res := parts[5]
	switch {
	case strings.HasPrefix(res, "assumed-role/"):
		seg := strings.Split(strings.TrimPrefix(res, "assumed-role/"), "/")
		if seg[0] != "" {
			return seg[0], nil
		}
	case strings.HasPrefix(res, "role/"):
		seg := strings.Split(res, "/")
		if last := seg[len(seg)-1]; last != "" {
			return last, nil
		}
	case strings.HasPrefix(res, "user/"):
		seg := strings.Split(res, "/")
		if last := seg[len(seg)-1]; last != "" {
			return "user:" + last, nil
		}
	}
	return "principal:" + arn, nil
}

// agentFromTags reads the agent tag out of a CUR 2.0 map column written as a
// JSON object. Only a string value names an agent; the value is printed on a
// page and in a CSV, so it is held to the printed-name rule.
func agentFromTags(raw, key string) (string, error) {
	if raw == "" || raw == "{}" || raw == "null" {
		return "", nil
	}
	if len(raw) > cloudMaxTagsBytes {
		return "", fmt.Errorf("the tags cell is %d bytes, over the %d byte limit", len(raw), cloudMaxTagsBytes)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return "", fmt.Errorf("the tags cell is not a JSON object: %v", err)
	}
	v, ok := obj[key].(string)
	if !ok {
		return "", nil
	}
	v = strings.TrimSpace(v)
	if why := plainname.Check("the agent tag "+key, v, curMaxNameBytes); why != "" {
		return "", errors.New(why)
	}
	return v, nil
}

func (r *curRead) sentence(conf curConfig, dryRun bool) string {
	var b strings.Builder
	if dryRun {
		b.WriteString("Would read ")
	} else {
		b.WriteString("Read ")
	}
	fmt.Fprintf(&b, "%d file%s of the AWS bill: ", r.files, plural(r.files))
	what := "Bedrock row"
	if !conf.defaultProd {
		what = "row of the products read"
		if len(r.lines) != 1 {
			what = "rows of the products read"
		}
		fmt.Fprintf(&b, "%d %s", len(r.lines), what)
	} else {
		fmt.Fprintf(&b, "%d %s%s", len(r.lines), what, plural(len(r.lines)))
	}
	fmt.Fprintf(&b, " (usage %s USD", exactMicros(r.usage))
	types := make([]string, 0, len(r.byType))
	for t := range r.byType {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		fmt.Fprintf(&b, ", %s %s USD", t, exactMicros(r.byType[t]))
	}
	b.WriteString(")")
	if r.otherProducts > 0 {
		fmt.Fprintf(&b, ", %d row%s of other products left unread", r.otherProducts, plural(r.otherProducts))
	}
	b.WriteString(".")
	if r.notRead > 0 {
		fmt.Fprintf(&b, " %d file%s not read: a Parquet or zip file (create the CUR 2.0 export with the "+
			"GZIP format for this reader), or a link, which is never followed.", r.notRead, plural(r.notRead))
	}
	return b.String()
}

// ------------------------------------------------------- the reconciliation

// AWSReconRow is one agent, model and region over the window.
type AWSReconRow struct {
	// Agent is the gateway's agent id, or the bill's: the agent tag, the
	// mapped role, "role:<name>" or "" (no agent in the bill).
	Agent string
	// AgentBasis says how the bill's side named the agent; "" when the bill
	// holds nothing for this row.
	AgentBasis string
	// Doors the journal's calls went through; none for money only the bill
	// knows.
	Doors         []string
	Model, Region string
	// GapMicros is gateway minus bill: negative is money AWS billed that the
	// journal did not record.
	GatewayMicros, BillMicros, GapMicros int64
	GatewayFallbackMicros                int64
	// NotYetBilledMicros is the part of GatewayMicros from calls after the
	// last hour the bill's usage covers: in the journal, not yet in the bill,
	// and left out of the gap and the status.
	NotYetBilledMicros int64
	GatewayCalls       int
	// GatewayLast is the journal's last call, BillLast the last hour the
	// bill's lines for this row cover, both RFC 3339 UTC or "".
	GatewayLast, BillLast string
	// LagHours is how far the journal's last call is ahead of what the bill
	// covers, in whole hours; 0 when the bill has caught up.
	LagHours int64
	Status   string
}

// AWSReconciliation is the journal against the bill over one window.
type AWSReconciliation struct {
	From, To                             string
	Rows                                 []AWSReconRow
	GatewayMicros, BillMicros, GapMicros int64
	// NotYetBilledMicros is the window's journal after the bill's coverage.
	NotYetBilledMicros int64
	// OtherLineTypes are the bill's lines that are not usage (credits, tax,
	// refunds), summed by type and kept apart: a credit pays the bill, it is
	// not usage any agent made.
	OtherLineTypes map[string]int64
	// BillCoveredThrough is the last hour the bill covers at all;
	// GatewayLatest the journal's latest call in the window; LagHours the
	// distance between them when the journal is ahead.
	BillCoveredThrough, GatewayLatest string
	LagHours                          int64
	Counts                            map[string]int
	// Doors are the journal's doors reconciled, with the region each reaches
	// ("" when not stated), in the order the setting names them.
	Doors                       []string
	DoorRegions                 map[string]string
	ToleranceCents, ToleranceBP int64
	Empty                       bool
}

func parseStoredTime(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func lagHours(ahead, behind time.Time) int64 {
	if ahead.IsZero() || behind.IsZero() || !ahead.After(behind) {
		return 0
	}
	return int64(ahead.Sub(behind) / time.Hour)
}

// ReconcileAWS sets the journal of the configured doors beside the bill. It
// only reads: no table is created, so a GET of the page changes nothing.
func ReconcileAWS(db *sql.DB, from, to string) (AWSReconciliation, error) {
	if (from != "" && !validDay(from)) || (to != "" && !validDay(to)) {
		return AWSReconciliation{}, errors.New("from and to are days written 2006-01-02")
	}
	conn, err := Load(db, awsCURID)
	if err != nil {
		return AWSReconciliation{}, err
	}
	conf, err := parseCURConfig(conn.Config)
	if err != nil {
		return AWSReconciliation{}, fmt.Errorf("the connector's settings: %w", err)
	}
	rec := AWSReconciliation{OtherLineTypes: map[string]int64{}, Counts: map[string]int{},
		Doors: conf.doorOrder, DoorRegions: conf.doors, ToleranceCents: conf.tolCents, ToleranceBP: conf.tolBP}
	hasBill, err := tableExists(db, "cur_lines")
	if err != nil {
		return rec, err
	}
	hasGateway, err := tableExists(db, "ai_calls")
	if err != nil {
		return rec, err
	}
	doorIn := strings.TrimSuffix(strings.Repeat("?,", len(conf.doorOrder)), ",")
	doorArgs := make([]any, 0, len(conf.doorOrder))
	for _, d := range conf.doorOrder {
		doorArgs = append(doorArgs, d)
	}
	gatewayWhere := `blocked=0 AND COALESCE(door,'` + DoorMain + `') IN (` + doorIn + `)`

	if from == "" || to == "" {
		latest := ""
		if hasBill {
			var d sql.NullString
			if err := db.QueryRow(`SELECT MAX(day) FROM cur_lines WHERE connector=?`, awsCURID).Scan(&d); err != nil {
				return rec, err
			}
			if d.Valid && d.String > latest {
				latest = d.String
			}
		}
		if hasGateway {
			var d sql.NullString
			if err := db.QueryRow(`SELECT MAX(day) FROM ai_calls WHERE `+gatewayWhere, doorArgs...).Scan(&d); err != nil {
				return rec, err
			}
			if d.Valid && d.String > latest {
				latest = d.String
			}
		}
		if latest == "" {
			rec.Empty, rec.From, rec.To = true, from, to
			return rec, nil
		}
		if !validDay(latest) {
			return rec, fmt.Errorf("the latest day on record, %q, is not a day", truncateForMessage(latest))
		}
		if to == "" {
			to = latest
		}
		if from == "" {
			t, _ := time.Parse("2006-01-02", to)
			from = t.AddDate(0, 0, -(reconcileDefaultDays - 1)).Format("2006-01-02")
		}
	}
	if from > to {
		return rec, errors.New("from is after to")
	}
	tf, _ := time.Parse("2006-01-02", from)
	tt, _ := time.Parse("2006-01-02", to)
	if tt.Sub(tf) > (reconcileMaxDays-1)*24*time.Hour {
		return rec, fmt.Errorf("the window is longer than %d days", reconcileMaxDays)
	}
	rec.From, rec.To = from, to

	// unstated marks the journal's side of a door with no region: it never
	// equals a bill row's key, even one whose region is empty.
	type key struct {
		agent, model, region string
		unstated             bool
	}
	rows := map[key]*AWSReconRow{}
	doorsOf := map[key]map[string]bool{}
	basesOf := map[key]map[string]bool{}
	get := func(k key) *AWSReconRow {
		r, ok := rows[k]
		if !ok {
			r = &AWSReconRow{Agent: k.agent, Model: k.model, Region: k.region}
			rows[k] = r
			doorsOf[k] = map[string]bool{}
			basesOf[k] = map[string]bool{}
		}
		return r
	}

	var coverage time.Time
	if hasBill {
		var maxEnd sql.NullString
		if err := db.QueryRow(`SELECT MAX(usage_end) FROM cur_lines WHERE connector=? AND line_type IN `+curUsageTypesSQL, awsCURID).Scan(&maxEnd); err != nil {
			return rec, err
		}
		if t, ok := parseStoredTime(maxEnd.String); ok {
			coverage = t
			rec.BillCoveredThrough = t.Format(time.RFC3339)
		}
		q, err := db.Query(`SELECT tag_agent, role, bill_model, region, line_type, SUM(cost_microusd), MAX(usage_end)
			FROM cur_lines WHERE connector=? AND day BETWEEN ? AND ?
			GROUP BY tag_agent, role, bill_model, region, line_type`, awsCURID, from, to)
		if err != nil {
			return rec, fmt.Errorf("summing the bill: %w", err)
		}
		for q.Next() {
			var tagAgent, role, model, region, ltype, last string
			var micros int64
			if err := q.Scan(&tagAgent, &role, &model, &region, &ltype, &micros, &last); err != nil {
				q.Close()
				return rec, err
			}
			if !curUsageTypes[ltype] {
				s, ok := addMicros(rec.OtherLineTypes[ltype], micros)
				if !ok {
					q.Close()
					return rec, errors.New("the bill's totals add up past what 64 bits can hold")
				}
				rec.OtherLineTypes[ltype] = s
				continue
			}
			agent, basis := billAgent(conf, tagAgent, role)
			if m, ok := conf.modelMap[model]; ok {
				model = m
			}
			k := key{agent, model, region, false}
			r := get(k)
			s, ok := addMicros(r.BillMicros, micros)
			if !ok {
				q.Close()
				return rec, errors.New("the bill's totals add up past what 64 bits can hold")
			}
			r.BillMicros = s
			basesOf[k][basis] = true
			if t, ok := parseStoredTime(last); ok {
				if prev, ok2 := parseStoredTime(r.BillLast); !ok2 || t.After(prev) {
					r.BillLast = t.Format(time.RFC3339)
				}
			}
		}
		q.Close()
		if err := q.Err(); err != nil {
			return rec, fmt.Errorf("summing the bill: %w", err)
		}
	}

	var latestCall time.Time
	if hasGateway {
		args := append([]any{}, doorArgs...)
		args = append(args, from, to)
		q, err := db.Query(`SELECT agent, COALESCE(door,'`+DoorMain+`'), model, ts, billed_microusd,
				CASE WHEN `+FallbackPricedSQL+` THEN billed_microusd ELSE 0 END, `+CallSQL+`
			FROM ai_calls WHERE `+gatewayWhere+` AND day BETWEEN ? AND ?`, args...)
		if err != nil {
			return rec, fmt.Errorf("summing the journal: %w", err)
		}
		for q.Next() {
			var agent, door, model, ts string
			var micros, fallback int64
			var isCall int
			if err := q.Scan(&agent, &door, &model, &ts, &micros, &fallback, &isCall); err != nil {
				q.Close()
				return rec, err
			}
			region := conf.doors[door]
			k := key{agent, model, region, region == ""}
			r := get(k)
			s, ok := addMicros(r.GatewayMicros, micros)
			if !ok {
				q.Close()
				return rec, errors.New("the journal's totals add up past what 64 bits can hold")
			}
			r.GatewayMicros = s
			r.GatewayFallbackMicros += fallback
			r.GatewayCalls += isCall // a guardrail's charge is money and no call (invariant 119)
			doorsOf[k][door] = true
			t, parsed := parseStoredTime(ts)
			// A call at or after the last hour the bill's usage covers is not
			// in the bill yet; with no bill read, no call is.
			if coverage.IsZero() || (parsed && !t.Before(coverage)) {
				r.NotYetBilledMicros += micros
			}
			if parsed {
				if last, ok2 := parseStoredTime(r.GatewayLast); !ok2 || t.After(last) {
					r.GatewayLast = t.Format(time.RFC3339)
				}
				if t.After(latestCall) {
					latestCall = t
				}
			}
		}
		q.Close()
		if err := q.Err(); err != nil {
			return rec, fmt.Errorf("summing the journal: %w", err)
		}
	}
	if !latestCall.IsZero() {
		rec.GatewayLatest = latestCall.Format(time.RFC3339)
		rec.LagHours = lagHours(latestCall, coverage)
	}

	for k, r := range rows {
		for _, d := range conf.doorOrder {
			if doorsOf[k][d] {
				r.Doors = append(r.Doors, d)
			}
		}
		var bases []string
		for b := range basesOf[k] {
			bases = append(bases, b)
		}
		sort.Strings(bases)
		r.AgentBasis = strings.Join(bases, " and ")
		billed := r.GatewayMicros - r.NotYetBilledMicros
		gap, okGap := subMicros(billed, r.BillMicros)
		if !okGap {
			return rec, errors.New("a row's gap is past what 64 bits can hold")
		}
		r.GapMicros = gap
		if last, ok := parseStoredTime(r.GatewayLast); ok {
			r.LagHours = lagHours(last, coverage)
		}
		if billed == 0 && r.BillMicros == 0 && r.NotYetBilledMicros > 0 {
			r.Status = StatusNotBilledYet
		} else {
			r.Status = reconStatus(true, r.BillMicros, r.GapMicros, conf.tolCents, conf.tolBP)
		}
		var okB, okG bool
		rec.BillMicros, okB = addMicros(rec.BillMicros, r.BillMicros)
		rec.GatewayMicros, okG = addMicros(rec.GatewayMicros, r.GatewayMicros)
		rec.NotYetBilledMicros += r.NotYetBilledMicros // at most GatewayMicros, already checked
		if !okB || !okG {
			return rec, errors.New("the window's totals add up past what 64 bits can hold")
		}
		rec.Counts[r.Status]++
		rec.Rows = append(rec.Rows, *r)
	}
	gap, okGap := subMicros(rec.GatewayMicros-rec.NotYetBilledMicros, rec.BillMicros)
	if !okGap {
		return rec, errors.New("the window's gap is past what 64 bits can hold")
	}
	rec.GapMicros = gap
	sort.Slice(rec.Rows, func(i, j int) bool {
		a, b := rec.Rows[i], rec.Rows[j]
		if a.Agent != b.Agent {
			return a.Agent < b.Agent
		}
		if a.Model != b.Model {
			return a.Model < b.Model
		}
		if a.Region != b.Region {
			return a.Region < b.Region
		}
		return len(a.Doors) > len(b.Doors)
	})
	rec.Empty = len(rec.Rows) == 0 && len(rec.OtherLineTypes) == 0
	return rec, nil
}

// subMicros is a - b, or false when it does not fit in 64 bits.
func subMicros(a, b int64) (int64, bool) {
	c := a - b
	if (b > 0 && c > a) || (b < 0 && c < a) {
		return 0, false
	}
	return c, true
}

// billAgent is the agent a bill row names, and how it was found.
func billAgent(conf curConfig, tagAgent, role string) (string, string) {
	switch {
	case tagAgent != "":
		return tagAgent, AgentByTag
	case role == "":
		return "", AgentByNothing
	}
	if a, ok := conf.roleAgents[role]; ok {
		return a, AgentByMappedRole
	}
	if strings.HasPrefix(role, "user:") || strings.HasPrefix(role, "principal:") {
		return role, AgentByRole
	}
	return "role:" + role, AgentByRole
}

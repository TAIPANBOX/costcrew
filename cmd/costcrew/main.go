// Command costcrew serves the FinOps analyst console.
//
// One static binary: no interpreter, no virtual environment, no second
// database engine in the process. Everything it needs at runtime is a
// directory to keep its state in.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/auth"
	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/deliver"
	"github.com/TAIPANBOX/costcrew/internal/detect"
	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/history"
	"github.com/TAIPANBOX/costcrew/internal/spiffe"
	"github.com/TAIPANBOX/costcrew/internal/sso"
	"github.com/TAIPANBOX/costcrew/internal/stack"
	"github.com/TAIPANBOX/costcrew/internal/store"
	"github.com/TAIPANBOX/costcrew/internal/typryx"
	"github.com/TAIPANBOX/costcrew/internal/web"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8321", "listen address; loopback by default, put a proxy in front for TLS and set -behind-tls")
	dir := flag.String("data", ".", "directory for the database, the journal and the signing key")
	estateName := flag.String("estate", world.EstateEnvDefault(),
		"which seeded estate a fresh store is built from: default, or meridian (a bank's AI agents, "+
			"on the scenario the stack's other consoles are filled from). Read when the store is "+
			"first built; a store keeps the estate it was built from and refuses to start under "+
			"another. Falls back to COSTCREW_ESTATE.")

	// Invariant 49. -addr's own help text says to put a proxy in front for
	// TLS; in that shape this process only ever sees plain HTTP on loopback,
	// so r.TLS is nil on every request it handles even though the browser's
	// own connection to the proxy is HTTPS end to end. Without this flag the
	// session cookie was never marked Secure in exactly the deployment this
	// binary documents as the recommended one.
	behindTLS := flag.Bool("behind-tls", auth.BehindTLSEnvDefault(),
		"mark every cookie this console issues Secure, regardless of what TLS "+
			"this process itself terminates; set this together with -addr's own "+
			"advice to put a TLS-terminating proxy in front, because this process "+
			"then only ever sees plain HTTP and would otherwise never mark a "+
			"cookie Secure. Falls back to COSTCREW_BEHIND_TLS.")

	// Invariant 110. A listen address that other machines can reach is refused
	// without -behind-tls, unless the operator says in so many words that plain
	// HTTP there is intended. The flag never changes the address; it only lets
	// the start through.
	insecureHTTP := flag.Bool("insecure-http", web.InsecureHTTPEnvDefault(),
		"allow this console to serve plain HTTP on a listen address that is not loopback. Without "+
			"-behind-tls it refuses to start on such an address unless this is set. Every cookie is "+
			"Secure there regardless, so a browser that reaches it over plain HTTP from anywhere but "+
			"localhost cannot sign in. Falls back to COSTCREW_INSECURE_HTTP.")

	// The governance stack is off until somebody points it somewhere. Nothing
	// is emitted by default, because a product that starts writing into a
	// shared event stream without being asked is one nobody trusts to install.
	events := flag.String("stack-events", "", "append agent-events to this NDJSON file; empty means off")
	passports := flag.String("stack-passports", "", "write Agent Passport documents here")
	host := flag.String("stack-host", "costcrew.local", "the agent:// authority for this installation")
	owner := flag.String("stack-owner", "", "the owning team or human on every passport")
	attest := flag.String("stack-attestation", "none", "none|oidc|spiffe-svid|enclave-key|mtls-cert")

	// The way back in. Nothing about this runs a server.
	// Where the SPIFFE workload API listens. Empty means this console holds no
	// attested identity and says so on every passport, which is the default
	// and the honest one.
	spiffeSock := flag.String("spiffe-socket", "",
		"the SPIFFE Workload API socket; empty means this console is not attested")

	// The TokenFuse gateway for the console's OWN spend (B4-STEP-TWO-SPEC.md
	// section 4: the supervisor's one planning call per sprint). Off unless
	// pointed somewhere, the same flag shape tools/run and tools/bench
	// already use, falling back to COSTCREW_GATEWAY so an installation can
	// set it once. Unlike tools/run's own -live, this console never falls
	// back to calling a vendor directly when it is unset: the plan-ask
	// handler refuses to spend rather than make an unmetered call from a
	// browser click, the same rule tools/bench's own -live already keeps.
	gateway := flag.String("gateway", deliver.GatewayEnvDefault(),
		"TokenFuse gateway for the supervisor's own planning calls, e.g. "+
			"http://127.0.0.1:4177; empty means the console cannot spend at all. "+
			"Falls back to COSTCREW_GATEWAY.")

	// The gateway that fronts the OpenAI wire, for a supervisor on an
	// openrouter engine. A TokenFuse process forwards one wire shape (its own
	// TOKENFUSE_WIRE, tokenfuse docs/26), so it is a second flag, not the
	// same URL on another path. Falls back to COSTCREW_GATEWAY_OPENAI.
	gatewayOpenAI := flag.String("gateway-openai", deliver.GatewayOpenAIEnvDefault(),
		"TokenFuse gateway for the supervisor's planning calls when its engine is "+
			"openrouter (a gateway whose TOKENFUSE_WIRE is openai), e.g. "+
			"http://127.0.0.1:4178. Falls back to COSTCREW_GATEWAY_OPENAI.")

	// Sign-in through the organisation's identity provider (invariant 74).
	// Off unless -oidc-issuer is set. Every flag falls back to its
	// COSTCREW_OIDC_* twin, and the client secret has no flag at all: it is
	// read from COSTCREW_OIDC_CLIENT_SECRET or from the file named here,
	// because a flag's value is visible to anybody who can list processes.
	oidcIssuer := flag.String("oidc-issuer", sso.EnvDefault(sso.Env.Issuer),
		"the OpenID Connect issuer URL (https, or http to loopback); empty means sign-in "+
			"through an identity provider is off. Falls back to "+sso.Env.Issuer+".")
	oidcClientID := flag.String("oidc-client-id", sso.EnvDefault(sso.Env.ClientID),
		"the client id registered at the provider. Falls back to "+sso.Env.ClientID+".")
	oidcSecretFile := flag.String("oidc-client-secret-file", sso.EnvDefault(sso.Env.SecretFile),
		"a file holding the client secret; or set "+sso.Env.Secret+" (never both). Falls back to "+
			sso.Env.SecretFile+".")
	oidcRedirect := flag.String("oidc-redirect-url", sso.EnvDefault(sso.Env.RedirectURL),
		"this console's callback as the browser reaches it, ending in "+sso.CallbackPath+
			", e.g. https://costcrew.example"+sso.CallbackPath+". Falls back to "+sso.Env.RedirectURL+".")
	oidcRoles := flag.String("oidc-roles", sso.EnvDefault(sso.Env.Roles),
		"claim value to role, as value=role;value=role with roles viewer, operator, admin; a "+
			"person whose claim maps to no role is refused, there is no default. Falls back to "+
			sso.Env.Roles+".")
	oidcRolesClaim := flag.String("oidc-roles-claim", sso.EnvDefault(sso.Env.RolesClaim),
		"the ID token claim the mapping reads (default groups). Falls back to "+sso.Env.RolesClaim+".")
	oidcUsernameClaim := flag.String("oidc-username-claim", sso.EnvDefault(sso.Env.UsernameClaim),
		"the claim a new account is named after (default email). Falls back to "+sso.Env.UsernameClaim+".")
	oidcScopes := flag.String("oidc-scopes", sso.EnvDefault(sso.Env.Scopes),
		"the scopes requested, space separated (default \"openid email profile\"). Falls back to "+
			sso.Env.Scopes+".")
	oidcOnly := flag.Bool("oidc-only", sso.EnvBool(sso.Env.Only),
		"switch password sign-in off except for accounts whose password was set with "+
			"-set-password, the way back in when the provider is down. Falls back to "+sso.Env.Only+".")

	// Invariant 76 and 77: typryx, asked for a typed hint about each new
	// anomaly after detection. Off unless pointed somewhere, falling back to
	// COSTCREW_TYPRYX_URL; the key is read from COSTCREW_TYPRYX_KEY by
	// internal/typryx and never from a flag, which a process listing shows.
	typryxURL := flag.String("typryx-url", typryx.URLEnvDefault(),
		"typryx to ask for a typed hint about each open anomaly after detection, e.g. "+
			"http://127.0.0.1:4320; empty (the default) asks nothing and changes nothing. "+
			"Falls back to COSTCREW_TYPRYX_URL; the key comes from COSTCREW_TYPRYX_KEY.")
	typryxMax := flag.Int("typryx-max-asks", 50,
		"with -typryx-url, ask about at most this many anomalies per start, largest by money first; "+
			"an anomaly already answered is never asked again")

	// How much of the installation's billing data a model may be sent
	// (invariant 70). The console builds one prompt of its own, the
	// supervisor's plan-ask, and this governs it the same way it governs the
	// runner's. full is today's behaviour and the default.
	promptData := flag.String("prompt-data", deliver.PromptDataEnvDefault(),
		"how much billing data a model may be sent: masked (the default: every name replaced by a "+
			"stable token, free text withheld), full (as it always was, asked for by name) or "+
			"aggregates (totals only). Anything else refuses to start. Falls back to COSTCREW_PROMPT_DATA.")
	// Invariant 104: the gateway's export folders, set by the launcher rather
	// than only on the connector's page, and read at start and then every
	// -focus-every. Off unless -focus-dir is given.
	focusDir := flag.String("focus-dir", connectors.FocusDirEnvDefault(),
		"the folder the main gateway's `tokenfuse focus-export` writes to; read at start and every "+
			"-focus-every into the AI pages. Empty (the default) leaves the connector to its page. "+
			"Falls back to "+connectors.FocusDirEnv+".")
	focusDirOpenAI := flag.String("focus-dir-openai", connectors.FocusDirOpenAIEnvDefault(),
		"the folder the OpenAI-wire gateway door's export writes to; needs -focus-dir. Falls back to "+
			connectors.FocusDirOpenAIEnv+".")
	focusDirBedrock := flag.String("focus-dir-bedrock", connectors.FocusDirBedrockEnvDefault(),
		"the folder the Bedrock gateway door's export writes to (the gateway-bedrock folder); needs "+
			"-focus-dir. Falls back to "+connectors.FocusDirBedrockEnv+".")
	focusEvery := flag.Duration("focus-every", connectors.DefaultFocusEvery,
		"with -focus-dir, how often the folders are read again; 0 reads them once, at start")
	focusReplace := flag.Bool("focus-replace-generated", false,
		"with -focus-dir, let the first import that finds real calls replace the generated estate "+
			"this console starts with; without it nothing is imported while that estate is there")
	setPw := flag.String("set-password", "", "create or reset an account as NAME:PASSWORD, then exit")
	setRole := flag.String("set-role", "admin", "the role a new -set-password account gets")
	weak := flag.Bool("allow-weak-password", false, "let -set-password set a password below the minimum, for a local demo account")
	rebuild := flag.Bool("rebuild-fixture", false, "drop the seeded estate, crew and history and build them again, then serve")
	flag.Parse()

	// Before anything reads the estate: every seed, page and test reads it
	// through the world package's variables, and Use is what sets them.
	if err := world.Use(*estateName); err != nil {
		log.Fatalf("costcrew: -estate: %v", err)
	}

	if *setPw != "" {
		if err := setPassword(*dir, *setPw, *setRole, *weak); err != nil {
			log.Fatalf("costcrew: %v", err)
		}
		return
	}

	// Before the store is opened or anything is rebuilt: a misspelt setting
	// that fell back to sending everything is the mistake this flag exists to
	// prevent. A restricting mode also creates its pseudonym key in -data here.
	// Invariant 110: refused before anything is written under -data, the
	// pseudonym key included, so a refusal leaves the directory as it was.
	if err := checkListenAddress(*addr, *behindTLS, *insecureHTTP); err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	mode, err := deliver.ConfigurePromptData(*promptData, *dir)
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	log.Printf("CostCrew: -prompt-data %s, from %s", mode, promptDataSource(flag.CommandLine))

	cfg := stack.Config{
		EventsPath: *events, PassportDir: *passports,
		Host: *host, Owner: *owner, Attestation: *attest,
		SpiffeSocket: *spiffeSock,
	}
	if *rebuild {
		if err := rebuildFixture(*dir); err != nil {
			log.Fatalf("costcrew: %v", err)
		}
	}
	// Validated before the store or the listener are even opened, the same
	// place tools/run's own -gateway is checked, and for the same reason: a
	// bad -gateway value is a configuration mistake, not a spending one, and
	// the sooner it is reported the less of a start has already happened
	// around it.
	gatewayURL, err := deliver.NormalizeGateway(*gateway)
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	gatewayOpenAIURL, err := deliver.NormalizeGatewayOpenAI(*gatewayOpenAI)
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	oidcCfg, err := sso.Load(sso.Inputs{
		Issuer: *oidcIssuer, ClientID: *oidcClientID, SecretFile: *oidcSecretFile,
		SecretEnv: os.Getenv(sso.Env.Secret), RedirectURL: *oidcRedirect, Roles: *oidcRoles,
		RolesClaim: *oidcRolesClaim, UsernameClaim: *oidcUsernameClaim, Scopes: *oidcScopes,
		Only: *oidcOnly,
	})
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	typryxBase, err := typryx.NormalizeURL(*typryxURL)
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	if *typryxMax < 0 {
		log.Fatalf("costcrew: -typryx-max-asks must be zero or more, got %d", *typryxMax)
	}
	// In demo mode nothing that can be metered is asked: a hosted typryx
	// backend bills per answer.
	if auth.DemoMode() && typryxBase != "" {
		log.Print("CostCrew: demo mode (COSTCREW_DEMO): -typryx-url is set and typryx is not asked")
		typryxBase = ""
	}
	tx := typryx.New(typryxBase, typryx.KeyFromEnv(), typryx.DefaultTimeout)
	focus, err := connectors.CheckFocusInput(connectors.FocusInput{
		Main: *focusDir, OpenAI: *focusDirOpenAI, Bedrock: *focusDirBedrock, Every: *focusEvery, ReplaceGenerated: *focusReplace,
	})
	if err != nil {
		log.Fatalf("costcrew: %v", err)
	}
	if err := run(*addr, *dir, cfg, gatewayURL, gatewayOpenAIURL, *behindTLS, oidcCfg, tx, *typryxMax, focus); err != nil {
		log.Fatalf("costcrew: %v", err)
	}
}

// setPassword opens the store, changes one account and exits.
//
// It never starts the listener, so it is safe to run against a directory a
// server is already serving: SQLite takes the write, and the running process
// reads the new hash on the next sign-in.
func setPassword(dir, spec, role string, weak bool) error {
	name, pw, ok := strings.Cut(spec, ":")
	if !ok {
		return fmt.Errorf("-set-password wants NAME:PASSWORD, got %q", spec)
	}
	st, err := store.Open(dir)
	if err != nil {
		return fmt.Errorf("opening the store in %s: %w", dir, err)
	}
	defer st.Close()
	reportStoreWarnings(st)
	au, err := auth.New(st, dir)
	if err != nil {
		return err
	}
	created, err := au.SetPassword(name, pw, role, weak)
	if err != nil {
		return err
	}
	if created {
		fmt.Printf("created %s as %s\n", name, role)
	} else {
		fmt.Printf("reset the password for %s; any session it had is now signed out\n", name)
	}
	if len(pw) < auth.MinPassword {
		fmt.Printf("WARNING: %q is %d characters, below the %d this console asks for.\n"+
			"Serve this installation on loopback only.\n", name, len(pw), auth.MinPassword)
	}
	return nil
}

// rebuildFixture empties everything this binary seeds, so the next start
// builds it again from the current fixture.
//
// Accounts, sessions and the journal are NOT touched. The journal is a hash
// chain and deleting from it would break the chain the audit page verifies;
// the accounts are the one thing in the database a person put there.
//
// It exists because the fixture is code: when the crew grows or a plane starts
// being derived from the ledger, an installation seeded last week keeps the
// old one, and the seeders correctly refuse to overwrite what is already
// there. This is the way to ask for the new one on purpose.
func rebuildFixture(dir string) error {
	st, err := store.Open(dir)
	if err != nil {
		return fmt.Errorf("opening the store in %s: %w", dir, err)
	}
	defer st.Close()
	reportStoreWarnings(st)
	seeded := []string{
		"comments", "artifacts", "tasks", "sprints",
		"attribution", "anomalies", "drivers",
		"explainers", "forecasts", "chargeback",
		"budgets", "allocation_rules", "charges", "analysts",
	}
	for _, t := range seeded {
		// A table this build does not know about is not an error: an older
		// database simply does not have it.
		if _, err := st.DB().Exec("DELETE FROM " + t); err != nil &&
			!strings.Contains(err.Error(), "no such table") {
			return fmt.Errorf("emptying %s: %w", t, err)
		}
	}
	if _, err := st.Journal("fixture_rebuilt", 0, map[string]any{
		"tables": strings.Join(seeded, ","),
	}); err != nil {
		return err
	}
	log.Printf("CostCrew: emptied the seeded tables; accounts and the journal are untouched")
	return nil
}

// abs is filepath.Abs with the error folded away: a path that cannot be
// resolved is compared as it was given, which is the safe direction because it
// can only make the comparison miss, never make it wrongly match.
func abs(p string) string {
	if p == "" {
		return ""
	}
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// reportStoreWarnings prints what the store did not stop for: a data file it
// could not make private, a vacuum that did not run (invariant 63). They are
// warnings and not errors because refusing to start on a mount that will not
// take a chmod would turn a hardening step into an outage; they are printed
// because a hardening step that fails silently is no hardening.
func reportStoreWarnings(st *store.Store) {
	for _, w := range st.Warnings() {
		log.Printf("CostCrew: WARNING: %s", w)
	}
}

func run(addr, dir string, scfg stack.Config, gatewayURL, gatewayOpenAIURL string, behindTLS bool, oidcCfg *sso.Config,
	tx *typryx.Client, typryxMax int, focus connectors.FocusInput) error {
	st, err := store.Open(dir)
	if err != nil {
		return fmt.Errorf("opening the store in %s: %w", dir, err)
	}
	defer st.Close()
	reportStoreWarnings(st)

	au, err := auth.New(st, dir)
	if err != nil {
		return fmt.Errorf("loading the signing key: %w", err)
	}
	var oidcProv *sso.Provider
	if oidcCfg != nil {
		if oidcProv, err = sso.New(st.DB(), *oidcCfg); err != nil {
			return fmt.Errorf("preparing the identity provider sign-in: %w", err)
		}
	}
	log.Print("CostCrew: " + oidcCfg.Describe())

	// The prompt-data policy masks the names in THIS store, so it is bound to
	// it now. Said out loud when it is not the default, because it changes what
	// the supervisor's plan-ask sends.
	deliver.BindActivePolicy(st.DB())
	if pol := deliver.ActivePolicy(); !pol.Full() {
		log.Printf("CostCrew: -prompt-data %s: %s", pol.Mode(), pol.ModeLine())
	}

	// Seeded once, never rebuilt: an existing estate is somebody's work, and a
	// start-up that quietly regenerates it destroys whatever was recorded
	// against those numbers.
	// A store keeps the estate it was built from. Starting it under another
	// would seed the second estate's analysts, owners and budgets beside the
	// first one's ledger, and nothing on any page would say so.
	if err := estate.CheckName(st.DB(), world.Name()); err != nil {
		return err
	}
	rows, err := estate.Seed(st.DB())
	if err != nil {
		return fmt.Errorf("building the estate: %w", err)
	}
	if rows > 0 {
		log.Printf("CostCrew: built the estate, %d charge rows", rows)
	}
	// charges.provenance and ai_calls, unconditionally: the AI page and the
	// KPI library read both on every render regardless of whether this
	// connector has ever been pointed at a folder, so a store that has never
	// imported anything still needs the column and the table to exist.
	if err := connectors.EnsureFocusSchema(st.DB()); err != nil {
		return fmt.Errorf("ensuring the FOCUS reader's schema: %w", err)
	}
	// An estate that carries the gateway's own export for its open month
	// (meridian) has it written in once, when the estate is first built,
	// the way an import would: the run grain and the AI desk's ledger for
	// that month are then one record.
	if rows > 0 {
		if n, err := connectors.SeedEstateCalls(st.DB(), world.GatewayCalls()); err != nil {
			return fmt.Errorf("seeding the gateway export: %w", err)
		} else if n > 0 {
			log.Printf("CostCrew: %d gateway calls for %s's open month", n, world.Name())
		}
	}
	// recommendations, unconditionally: the optimizer's own packet section
	// and the /rightsizing page both read it on every render regardless of
	// whether a rightsizing connector has ever been pointed at a folder.
	if err := connectors.EnsureRecommendationsSchema(st.DB()); err != nil {
		return fmt.Errorf("ensuring the rightsizing readers' schema: %w", err)
	}
	// licences, unconditionally: the SaaS page and the renewals packet
	// section read it on every render regardless of whether the saas-seats
	// connector has ever been pointed at a folder, the same reason above.
	if err := connectors.EnsureLicenceSchema(st.DB()); err != nil {
		return fmt.Errorf("ensuring the saas-seats reader's schema: %w", err)
	}
	// budget_recommendations, unconditionally: the finops-partner's own
	// packet section reads it on every render regardless of whether a
	// budget-recommendation connector has ever been pointed at a folder.
	if err := connectors.EnsureBudgetRecommendationsSchema(st.DB()); err != nil {
		return fmt.Errorf("ensuring the budget-recommendation readers' schema: %w", err)
	}
	if err := estate.SeedBudgets(st.DB()); err != nil {
		return fmt.Errorf("setting budgets: %w", err)
	}
	if err := finops.SeedRules(st.DB()); err != nil {
		return fmt.Errorf("setting allocation rules: %w", err)
	}
	if n, err := crew.SeedRoster(st.DB(), scfg.Owner); err != nil {
		return fmt.Errorf("seeding the roster: %w", err)
	} else if n > 0 {
		log.Printf("CostCrew: %d analysts on the roster", n)
	}
	// An installation seeded before the mandate existed gets it now, without
	// its roster being replaced: only blank columns are written.
	if n, err := crew.BackfillMandate(st.DB(), scfg.Owner); err != nil {
		return fmt.Errorf("filling in the roster's mandate: %w", err)
	} else if n > 0 {
		log.Printf("CostCrew: filled in the mandate for %d analysts", n)
	}
	// The column first: SeedOwners moves charges between people, and it cannot
	// do that before there is a column recording who a charge belonged to.
	// Who answered for a charge, recorded ON the charge.
	if err := crew.EnsureOwnershipHistory(st.DB()); err != nil {
		return fmt.Errorf("ownership history: %w", err)
	}
	// allocation.rule's own structured target (C2-SPEC.md section 2) and,
	// since then, driver.recurring's and driver.one-time's own
	// (DRIVER-WINDOW-SPEC.md section 2) -- the SAME column, for an
	// installation that has never seen it before.
	if err := crew.EnsureOptionTarget(st.DB()); err != nil {
		return fmt.Errorf("option target column: %w", err)
	}
	// Who an option's answer was given on behalf of, and why, for the one
	// case that carries both: an admin answering a request addressed to an
	// owner who is somebody else.
	if err := crew.EnsureOptionBehalf(st.DB()); err != nil {
		return fmt.Errorf("option on-behalf columns: %w", err)
	}

	// More than one person to answer for the estate.
	// The SAME name SeedRoster stamped, which is "unclaimed" when no -stack-owner
	// was given. Passing scfg.Owner here matched nothing on a fresh install with
	// no flag, so five owners were created and none of them was given an agent.
	if acc, moved, err := crew.SeedOwners(st.DB(), au, crew.SeededOwner(scfg.Owner)); err != nil {
		return fmt.Errorf("seeding owners: %w", err)
	} else if acc > 0 || moved > 0 {
		log.Printf("CostCrew: %d owner account(s) created with no usable password "+
			"(set one with -set-password), %d agent(s) placed with them", acc, moved)
	}

	// Rights naming something this console no longer has.
	if n, err := crew.DropRetiredRights(st.DB()); err != nil {
		return fmt.Errorf("dropping retired rights: %w", err)
	} else if n > 0 {
		log.Printf("CostCrew: dropped a retired right from %d analyst(s); it named an "+
			"intake queue that was never built", n)
	}

	// Skill names this console has renamed, so an installation seeded before
	// the rename does not sit forever on a skill rightsForSkill no longer
	// recognises.
	if n, err := crew.RenameRetiredSkills(st.DB()); err != nil {
		return fmt.Errorf("renaming retired skill names: %w", err)
	} else if n > 0 {
		log.Printf("CostCrew: renamed a retired skill name on %d analyst(s)", n)
	}

	// Attestations this console invented before it knew better. Only those
	// with no evidence behind them; a recorded one survives.
	if n, err := crew.ClearFabricated(st.DB()); err != nil {
		return fmt.Errorf("clearing fabricated attestations: %w", err)
	} else if n > 0 {
		log.Printf("CostCrew: cleared %d attestation(s) this console had invented "+
			"from permission lists; those agents now report as unattested, which they are", n)
	}

	// The ROSTER, not the fixture: an analyst hired through the console after
	// the first start exists only here, and a passport run that read the
	// fixture would quietly publish yesterday's crew.
	roster, err := crew.Roster(st.DB())
	if err != nil {
		return fmt.Errorf("reading the roster: %w", err)
	}
	// Two writers, one file, and one of them is a hash chain.
	//
	// The store's journal and the agent-event stream are both append-only
	// NDJSON, and nothing about either name stops somebody pointing
	// -stack-events at the journal. They interleave, the chain no longer
	// verifies, and the audit page reports a break that nobody caused. I did
	// exactly this while testing the trailryx integration, which is how it is
	// here rather than in a list of things that could go wrong.
	if abs(scfg.EventsPath) == abs(st.JournalPath()) {
		return fmt.Errorf("-stack-events points at %s, which is the store's own "+
			"hash-chained journal. Two writers appending to one chain breaks it, "+
			"and the break looks like tampering. Use a different file",
			st.JournalPath())
	}
	em, err := stack.Open(scfg)
	if err != nil {
		return fmt.Errorf("opening the event stream: %w", err)
	}
	defer em.Close()

	// The identity this process was issued, if it was issued one.
	//
	// A failure here STOPS the start. An operator who passed a socket path
	// expects to be attested, and carrying on unattested would leave every
	// passport saying "none" while they believed otherwise, which is the
	// quietest way to be wrong about a security property.
	if scfg.SpiffeSocket != "" {
		src, err := spiffe.Open(context.Background(), scfg.SpiffeSocket)
		if err != nil {
			return fmt.Errorf("fetching this console's own SVID: %w", err)
		}
		defer src.Close()
		id := src.Identity()
		em.SetRuntimeIdentity(id.ID)
		log.Printf("CostCrew: attested as %s, valid until %s (serial %s)",
			id.ID, id.Expires.UTC().Format(time.RFC3339), id.Serial)
	}
	// The hash chain always records the work; the agent-event stream is added
	// when the governance plane is switched on. The chain is the one that has
	// to be complete, so it does not depend on a flag.
	var rec anomaly.Recorder = st.AsRecorder()
	if em.On() {
		rec = store.Tee(st.AsRecorder(), em)
		log.Printf("CostCrew: emitting agent-events to %s", scfg.EventsPath)
		if n, err := em.WritePassports(roster); err != nil {
			return fmt.Errorf("writing passports: %w", err)
		} else if n > 0 {
			log.Printf("CostCrew: published %d Agent Passports to %s", n, scfg.PassportDir)
		}
	}

	// Detection runs on start and reconciles rather than replaces, so a
	// restart never disturbs a decision somebody already made.
	found, added, err := anomaly.Run(st.DB(), time.Now(), detect.Default(), rec)
	if err != nil {
		return fmt.Errorf("running detection: %w", err)
	}
	log.Printf("CostCrew: %d anomalies, %d of them new", found, added)

	// Invariant 76: typryx's hints, AFTER detection and off the start's own
	// path. Detection above has already finished and nothing below waits for
	// typryx: the pass runs beside the listener, and a typryx that is down
	// costs it three timeouts before it stops asking, never a start. Without
	// -typryx-url this whole block is skipped, the hint columns are never
	// added, and the console is the console it was (invariant 77).
	hintCtx, stopHints := context.WithCancel(context.Background())
	defer stopHints()
	if tx != nil {
		if err := anomaly.EnsureHintColumns(st.DB()); err != nil {
			return fmt.Errorf("adding the hint columns: %w", err)
		}
		ids, err := anomaly.NeedingHint(st.DB(), typryxMax)
		if err != nil {
			return fmt.Errorf("listing anomalies for typryx: %w", err)
		}
		log.Printf("CostCrew: asking typryx for a typed hint on %d anomalies, in the background", len(ids))
		go func() {
			sum := typryx.HintAnomalies(hintCtx, st.DB(), tx, ids, rec)
			log.Printf("CostCrew: typryx: %d asked, %d hinted, %d with no hint%s", sum.Asked, sum.Hinted, sum.NoHint,
				map[bool]string{true: "; stopped early, typryx stopped answering", false: ""}[sum.Stopped])
		}()
	}

	// The board is seeded from the anomalies, so every finding arrives with
	// its investigation already open rather than as a row nobody owns.
	var seeds []crew.AnomalySeed
	if list, err := anomaly.List(st.DB(), anomaly.Filter{}); err == nil {
		for _, a := range list {
			seeds = append(seeds, crew.AnomalySeed{
				ID: a.ID, Source: a.Source, Service: a.Service,
				Day: a.Day, Direction: a.Direction, Excess: a.Excess,
			})
		}
	}
	sp, tk, ar, err := crew.Seed(st.DB(), seeds)
	if err != nil {
		return fmt.Errorf("seeding the board: %w", err)
	}
	if sp > 0 {
		log.Printf("CostCrew: %d sprints, %d tasks, %d deliverables", sp, tk, ar)

		// Who went past their guard this month, said out loud rather than only
		// drawn on a page. The console has always been able to show it; nothing
		// told anybody who was not looking.
		if past, by, err := crew.CheckGuards(st.DB(), world.LastDay[:7], rec); err != nil {
			return fmt.Errorf("checking the guards: %w", err)
		} else if past > 0 {
			log.Printf("CostCrew: %d %s past their guard this month, by %s in total",
				past, map[bool]string{true: "analyst is", false: "analysts are"}[past == 1], by)
		}

		// A fresh installation gets a past: findings that were worked, forecasts
		// that were frozen and later scored, explainers in review, and a
		// conversation on the board. Every part of it checks first whether it has
		// already run, so a restart never moves a decision somebody made.
		// The estate's own closed months and routines, when it has them
		// (meridian): its chargeback months are closed as the scenario
		// closed them, and its FinOps routines are on the board.
		if p := world.Current(); p != nil {
			for _, m := range p.ClosedMonths() {
				if closed, err := finops.IsClosed(st.DB(), m); err != nil {
					return err
				} else if !closed {
					if err := finops.Close(st.DB(), m, p.Owners[0]); err != nil {
						return fmt.Errorf("closing %s: %w", m, err)
					}
				}
			}
			if _, err := finops.SeedOutcomes(st.DB(), p); err != nil {
				return fmt.Errorf("seeding the business outcomes: %w", err)
			}
			if n, err := crew.SeedRoutines(st.DB()); err != nil {
				return fmt.Errorf("seeding the routines: %w", err)
			} else if n > 0 {
				log.Printf("CostCrew: %d routine runs on the board", n)
			}
		}
		if hc, err := history.Seed(st.DB(), rec); err != nil {
			return fmt.Errorf("seeding the history: %w", err)
		} else if hc.Triaged+hc.Forecasts+hc.Explainers+hc.Comments > 0 {
			log.Printf("CostCrew: history: %d findings taken, %d answered, %d accepted, %d dismissed; "+
				"%d forecasts frozen, %d explainers, %d comments",
				hc.Triaged, hc.Explained, hc.Accepted, hc.Dismissed,
				hc.Forecasts, hc.Explainers, hc.Comments)
		}
	}

	n, err := au.Count()
	if err != nil {
		return err
	}
	if n == 0 {
		log.Print("CostCrew: no accounts yet. The first account created at /signup")
		log.Print("          becomes the admin of this installation. Do that before")
		log.Print("          you hand the address to anyone.")
	}
	if auth.DemoMode() {
		log.Print("CostCrew: demo mode (COSTCREW_DEMO): the plan-ask is refused before any call, " +
			"the cadence switch cannot be turned on and typryx is not asked")
	}

	if gatewayURL == "" && gatewayOpenAIURL == "" {
		log.Print("CostCrew: no -gateway configured; the supervisor's plan-ask cannot spend " +
			"and will refuse every ask with one sentence")
	}

	// Invariant 104: the gateway's export, read beside the listener so a
	// large folder never holds the start.
	focusCtx, stopFocus := context.WithCancel(context.Background())
	defer stopFocus()
	if focus.On() {
		if err := connectors.ApplyFocusInput(st.DB(), focus); err != nil {
			return fmt.Errorf("saving -focus-dir on the connector: %w", err)
		}
		log.Printf("CostCrew: reading the gateway's export from %s%s, %s", focus.Main,
			map[bool]string{true: " and the OpenAI-wire door's from " + focus.OpenAI, false: ""}[focus.OpenAI != ""]+
				map[bool]string{true: " and the Bedrock door's from " + focus.Bedrock, false: ""}[focus.Bedrock != ""],
			map[bool]string{true: "once, at start", false: "at start and every " + focus.Every.String()}[focus.Every == 0])
		go connectors.WatchFocus(focusCtx, st.DB(), focus, rec, log.Printf)
	} else {
		log.Print("CostCrew: no -focus-dir; the AI pages read the gateway only when a person imports " +
			"its export on the TokenFuse FOCUS export connector")
	}

	// Invariant 49: said out loud, the same way the gateway posture above is,
	// because a cookie's Secure bit is a security property and not one a
	// deployment should have to grep the flags to discover.
	if behindTLS {
		log.Print("CostCrew: -behind-tls set; every cookie is marked Secure regardless of " +
			"what TLS this process itself terminates. A browser reaching this address " +
			"directly over plain HTTP, localhost excepted, will drop every cookie it is " +
			"given, and nobody will be able to sign in.")
	} else {
		log.Print("CostCrew: -behind-tls not set; a cookie is marked Secure only when this " +
			"process itself terminates TLS, which -addr's own recommended deployment " +
			"(a proxy in front) never does -- set -behind-tls there")
	}
	// web.NewHTTPServer, not a literal http.Server: the read, write and idle
	// timeouts live with the handler they were measured against (invariant 59),
	// and a literal here is how they went unset.
	// Invariant 110: a listener other machines can reach marks every cookie
	// Secure, whatever -behind-tls says.
	exposed := !web.LoopbackListen(addr)
	if exposed {
		log.Printf("CostCrew: %s is not a loopback address: every cookie is marked Secure whatever "+
			"-behind-tls says. A browser that reaches this address over plain HTTP from anywhere but "+
			"localhost drops every cookie, and sign-in cannot work that way: put a TLS proxy in front.", addr)
	}
	srv := web.NewHTTPServer(addr, web.New(st, au, web.Stack{
		Recorder: rec, Host: scfg.Host, EventsPath: scfg.EventsPath,
		Passports: em.WritePassports, PassportFor: em.PassportFor,
		Delegation: em.Delegation, Gateway: gatewayURL, GatewayOpenAI: gatewayOpenAIURL,
		BehindTLS: behindTLS, Exposed: exposed, OIDC: oidcProv,
	}))

	// Shut down on a signal rather than being killed mid-write: the journal is
	// a hash chain, and a half-written line is a break a verifier has to
	// report.
	idle := make(chan struct{})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("costcrew: shutdown: %v", err)
		}
		close(idle)
	}()

	log.Printf("CostCrew listening on http://%s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-idle
	return nil
}

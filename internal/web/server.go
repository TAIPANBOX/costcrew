// Package web serves the console.
//
// The port is held to the Python original's observable HTTP surface by the
// parity gate in tools/parity, so every handler here has a golden capture it
// must reproduce byte for byte. Routes that are not built yet are deliberately
// absent rather than stubbed: a stub returns 200 with the wrong body, which the
// gate reports as WRONG, while an absent route returns 404, which it reports as
// NOT YET. Those need opposite responses from a person, so they must not look
// alike.
package web

import (
	"database/sql"
	_ "embed"
	"fmt"
	"net/http"
	"strings"

	"github.com/TAIPANBOX/agent-stack-go/v2/passport"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/auth"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/sso"
	"github.com/TAIPANBOX/costcrew/internal/store"
)

type Server struct {
	st         *store.Store
	au         *auth.Auth
	db         *sql.DB
	rec        anomaly.Recorder
	host       string
	eventsPath string

	// Optional hooks into the governance stack. Nil when it is switched off,
	// which is the default and a perfectly good answer.
	passports func([]crew.Analyst) (int, error)
	delegate  func(operator, analyst string) []string

	// passportFor renders one analyst's document. The card shows exactly what
	// the writer publishes, so the page cannot claim an attestation the file
	// on disk does not carry.
	passportFor func(crew.Analyst) passport.Passport
	mux         *http.ServeMux

	// gateway is the TokenFuse gateway this console's own spend goes
	// through, already normalized (deliver.NormalizeGateway). Empty means
	// "not configured", and B4-STEP-TWO-SPEC.md section 4's plan-ask
	// handler refuses to spend at all rather than falling back to a direct,
	// unmetered vendor call the way tools/run's own -live does: a console
	// that can spend real money from a browser click should never fall
	// back to that merely because nobody configured routing. This is
	// tools/bench's own rule ("-live needs -gateway"), not tools/run's
	// permissive one, and internal/web/planning.go's own comment on
	// askPlan says so again where the refusal actually fires.
	gateway string

	// gatewayOpenAI is the gateway that fronts the OpenAI wire
	// (-gateway-openai), for a supervisor hired on an openrouter engine. With
	// either gateway set, the plan-ask goes through the one that fronts the
	// supervisor's engine or is refused (deliver.Gateway.RouteFor); it never
	// goes direct.
	gatewayOpenAI string

	// behindTLS is -behind-tls (invariant 49): true means a TLS-terminating
	// proxy sits in front of this process, the shape -addr's own help text
	// recommends, so every cookie this server issues is marked Secure even
	// though r.TLS is nil on every request this process itself sees. See
	// setCookie, the one place that decision is made.
	behindTLS bool

	// exposed is Stack.Exposed: the listen address is not loopback, so every
	// cookie is Secure (invariant 110). See setCookie.
	exposed bool

	// oidc is sign-in through the organisation's identity provider
	// (invariant 74), nil unless -oidc-issuer is set. While it is set,
	// registration here is closed: accounts come from the provider, and the
	// first admin is whoever the provider's mapping makes one, or the
	// command line's -set-password.
	oidc *sso.Provider
}

// Stack is the optional wiring into the governance plane.
type Stack struct {
	Recorder    anomaly.Recorder
	Host        string
	EventsPath  string
	Passports   func([]crew.Analyst) (int, error)
	PassportFor func(crew.Analyst) passport.Passport
	Delegation  func(operator, analyst string) []string
	// Gateway is the TokenFuse gateway URL for the console's own spend
	// (B4-STEP-TWO-SPEC.md section 4), already normalized by the caller
	// (cmd/costcrew/main.go, the same deliver.NormalizeGateway tools/run
	// and tools/bench both validate -gateway with). Empty switches the
	// plan-ask feature's spending off; see Server.gateway.
	Gateway string
	// GatewayOpenAI is -gateway-openai, normalized the same way; see
	// Server.gatewayOpenAI.
	GatewayOpenAI string
	// BehindTLS is -behind-tls: true when a TLS-terminating proxy sits in
	// front of this process (invariant 49). See Server.behindTLS.
	BehindTLS bool
	// Exposed is true when the listen address is not loopback (invariant
	// 110): every cookie is then Secure whatever -behind-tls says. Zero means
	// loopback, which is what every test harness builds.
	Exposed bool
	// OIDC is the identity provider sign-in, nil when it is not configured.
	OIDC *sso.Provider
}

// New builds the console. A zero Stack means the governance plane is switched
// off, which is the default and a perfectly good answer.
func New(st *store.Store, au *auth.Auth, sk Stack) *Server {
	host := sk.Host
	if host == "" {
		host = "costcrew.local"
	}
	s := &Server{st: st, au: au, db: st.DB(), rec: sk.Recorder, host: host,
		eventsPath: sk.EventsPath, passports: sk.Passports,
		passportFor: sk.PassportFor,
		delegate:    sk.Delegation, gateway: sk.Gateway, gatewayOpenAI: sk.GatewayOpenAI,
		behindTLS: sk.BehindTLS, exposed: sk.Exposed, oidc: sk.OIDC, mux: http.NewServeMux()}
	s.routes()
	return s
}

// ServeHTTP routes, and handles the three inbound link shapes BEFORE the mux
// sees them.
//
// http.ServeMux cleans a path before matching, which collapses the // in an
// agent:// URI and answers 307 to the tidied form. It does eventually land,
// and "eventually" is doing work there: the link is in an email, and a mail
// client that does not follow a redirect, or a person copying the URL out of
// a plain-text message, gets a round trip that did not have to exist. These
// are addresses somebody else's software builds; the console accommodates
// them rather than requiring them to be escaped.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Before anything else, so no response, an error or a redirect included,
	// leaves without the headers, and no handler reads a body that is over its
	// cap (edge.go, invariants 59 and 79).
	s.securityHeaders(w, r)
	noStore(w, r)
	if !limitBody(w, r) {
		return
	}
	switch {
	case strings.HasPrefix(r.URL.Path, "/a/"):
		r.SetPathValue("uri", strings.TrimPrefix(r.URL.Path, "/a/"))
		s.byAgentURI(w, r)
		return
	case strings.HasPrefix(r.URL.Path, "/i/"):
		r.SetPathValue("ref", strings.TrimPrefix(r.URL.Path, "/i/"))
		s.byIncident(w, r)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.healthz)

	s.mux.HandleFunc("GET /signup", s.signupPage)
	s.mux.HandleFunc("POST /signup", s.signupSubmit)
	s.mux.HandleFunc("GET /login", s.loginPage)
	s.mux.HandleFunc("POST /login", s.loginSubmit)
	s.mux.HandleFunc("GET /login/oidc", s.oidcStart)
	s.mux.HandleFunc("GET /login/oidc/callback", s.oidcCallback)
	s.mux.HandleFunc("POST /logout", s.logout)

	// Aliases the original keeps for links that predate a rename. They carry
	// no content of their own, which is why the gate records where a redirect
	// POINTS as well as that it happened.
	s.mux.HandleFunc("GET /calendar", s.redirect("/board?view=month"))
	s.mux.HandleFunc("GET /stats", s.redirect("/staff"))

	s.mux.HandleFunc("GET /intake/template/{name}", s.intakeTemplate)
	s.mux.HandleFunc("GET /intake", s.intakePage)
	s.mux.HandleFunc("POST /intake/check", s.intakeCheck)
	s.mux.HandleFunc("POST /intake/apply", s.intakeApply)
	s.mux.HandleFunc("GET /export/budget.csv", s.exportBudget)

	s.mux.HandleFunc("GET /{$}", s.overview)
	s.mux.HandleFunc("GET /anomalies", s.anomalies)
	s.mux.HandleFunc("GET /anomalies/{id}", s.anomalyPage)
	s.mux.HandleFunc("POST /anomalies/{id}/assign", s.anomalyAction("assign"))
	s.mux.HandleFunc("POST /anomalies/{id}/explain", s.anomalyAction("explain"))
	s.mux.HandleFunc("POST /anomalies/{id}/dismiss", s.anomalyAction("dismiss"))
	s.mux.HandleFunc("GET /budgets", s.budgets)
	s.mux.HandleFunc("GET /board", s.board)
	s.mux.HandleFunc("GET /sprints", s.sprints)
	s.mux.HandleFunc("GET /sprint/{id}", s.sprintPage)
	s.mux.HandleFunc("GET /task/{id}", s.taskPage)
	s.mux.HandleFunc("POST /task/{id}/assign", s.taskAction("assign"))
	s.mux.HandleFunc("POST /task/{id}/block", s.taskAction("block"))
	s.mux.HandleFunc("POST /task/{id}/comment", s.taskAction("comment"))
	s.mux.HandleFunc("POST /artifact/{id}/post", s.artifactAction("post"))
	s.mux.HandleFunc("POST /artifact/{id}/return", s.artifactAction("return"))
	s.mux.HandleFunc("GET /staff", s.staff)
	s.mux.HandleFunc("GET /staff/new", s.hirePage)
	s.mux.HandleFunc("POST /staff/create", s.hire)
	s.mux.HandleFunc("GET /owners", s.owners)
	s.mux.HandleFunc("GET /staff/{name}", s.analyst)
	s.mux.HandleFunc("GET /staff/{name}/passport.json", s.analystPassport)
	s.mux.HandleFunc("GET /staff/{name}/edit", s.rebriefPage)
	s.mux.HandleFunc("POST /staff/{name}/remove", s.removeAnalyst)
	s.mux.HandleFunc("POST /staff/{name}/transfer", s.transferAnalyst)
	s.mux.HandleFunc("POST /staff/{name}/update", s.rebrief)
	s.mux.HandleFunc("POST /staff/{name}/state", s.setAnalystState)

	s.mux.HandleFunc("GET /allocation", s.allocation)
	s.mux.HandleFunc("POST /allocation/rule/{id}", s.setRule)
	s.mux.HandleFunc("GET /chargeback", s.chargeback)
	s.mux.HandleFunc("POST /chargeback/close", s.closePeriod)
	s.mux.HandleFunc("POST /chargeback/reopen", s.reopenPeriod)
	s.mux.HandleFunc("GET /results", s.results)

	s.mux.HandleFunc("GET /export/allocation.csv", s.exportAllocation)
	s.mux.HandleFunc("GET /export/gl.csv", s.exportGL)
	s.mux.HandleFunc("GET /export/showback.csv", s.exportShowback)
	s.mux.HandleFunc("GET /export/results.csv", s.exportResultsCSV)
	s.mux.HandleFunc("GET /export/results.md", s.exportResultsMD)
	s.mux.HandleFunc("GET /export/crew.csv", s.exportCrewCSV)
	s.mux.HandleFunc("GET /export/exec-packet.md", s.exportExecPacket)

	s.mux.HandleFunc("GET /connectors", s.connectors)
	s.mux.HandleFunc("GET /connectors/{id}", s.connectorPage)
	s.mux.HandleFunc("POST /connectors/{id}/save", s.connectorAction("save"))
	s.mux.HandleFunc("POST /connectors/{id}/test", s.connectorAction("test"))
	s.mux.HandleFunc("POST /connectors/{id}/import", s.connectorAction("import"))
	s.mux.HandleFunc("GET /rightsizing", s.rightsizing)
	s.mux.HandleFunc("GET /reconciliation", s.reconciliation)
	s.mux.HandleFunc("GET /export/reconciliation.csv", s.exportReconciliation)
	s.mux.HandleFunc("GET /reconciliation/aws", s.awsReconciliation)
	s.mux.HandleFunc("GET /export/reconciliation-aws.csv", s.exportAWSReconciliation)
	s.mux.HandleFunc("GET /engines", s.engines)
	s.mux.HandleFunc("GET /accounts", s.accounts)
	s.mux.HandleFunc("POST /accounts/create", s.accountAction("create"))
	s.mux.HandleFunc("POST /accounts/role", s.accountAction("role"))
	s.mux.HandleFunc("POST /accounts/remove", s.accountAction("remove"))
	s.mux.HandleFunc("GET /audit", s.audit)

	s.mux.HandleFunc("GET /kpis", s.kpis)
	s.mux.HandleFunc("GET /utilisation", s.utilisation)
	s.mux.HandleFunc("GET /saas", s.saas)
	s.mux.HandleFunc("GET /ai", s.ai)
	s.mux.HandleFunc("GET /ai/runs", s.aiRuns)
	s.mux.HandleFunc("GET /ai/runs/{run}", s.aiRun)
	s.mux.HandleFunc("GET /export/results.html", s.exportResultsHTML)

	s.mux.HandleFunc("GET /teams", s.teams)
	s.mux.HandleFunc("GET /team/{name}", s.team)
	s.mux.HandleFunc("GET /desks", s.desks)
	s.mux.HandleFunc("GET /services", s.services)
	s.mux.HandleFunc("GET /search", s.search)

	// Where an alert's links land. heraldyx addresses things by what the
	// stack knows - an agent:// URI, an owner - rather than by this
	// console's row ids, and all three answered 404 until these existed.
	// /a/ and /i/ are handled in ServeHTTP, before the mux cleans the path.
	s.mux.HandleFunc("GET /o/{name}", s.owner)
	s.mux.HandleFunc("GET /service/{name}", s.service)
	s.mux.HandleFunc("GET /desk/{name}", s.desk)
	s.mux.HandleFunc("POST /desk/{name}/lift", s.liftHalt)

	s.mux.HandleFunc("GET /forecast", s.forecast)
	s.mux.HandleFunc("POST /forecast/freeze", s.freezeForecast)
	s.mux.HandleFunc("GET /explainers", s.explainers)
	s.mux.HandleFunc("POST /explainers/commission", s.commissionExplainer)
	s.mux.HandleFunc("POST /explainers/{id}/publish", s.explainerAction("publish"))
	s.mux.HandleFunc("POST /explainers/{id}/return", s.explainerAction("return"))
	s.mux.HandleFunc("GET /leadership", s.leadership)
	s.mux.HandleFunc("GET /cadence", s.cadencePage)
	s.mux.HandleFunc("POST /cadence", s.setCadence)
	s.mux.HandleFunc("GET /sprint/plan", s.planPage)
	s.mux.HandleFunc("POST /sprint/plan", s.approvePlan)
	s.mux.HandleFunc("POST /sprint/plan/ask", s.askPlan)
	s.mux.HandleFunc("POST /sprint/plan/approve-model", s.approveModelPlan)
	s.mux.HandleFunc("POST /sprint/{id}/close", s.closeSprint)
	s.mux.HandleFunc("POST /sprint/{id}/supervise", s.superviseSprint)
	s.mux.HandleFunc("GET /sprint/{id}/decisions/{owner}", s.decisionPage)
	s.mux.HandleFunc("POST /option/{artifact}/{ordinal}/apply", s.optionAction("apply"))
	s.mux.HandleFunc("POST /option/{artifact}/{ordinal}/refuse", s.optionAction("refuse"))
	s.mux.HandleFunc("GET /static/app.css", s.styleCSS)
}

// ------------------------------------------------------------------ session

// current returns the signed-in user, or nil. An expired or forged cookie is
// simply nobody, never an error the caller has to branch on.
func (s *Server) current(r *http.Request) *auth.User {
	c, err := r.Cookie(auth.SessionCookie)
	if err != nil {
		return nil
	}
	u, err := s.au.SessionUser(c.Value)
	if err != nil {
		return nil
	}
	return u
}

func (s *Server) sessionToken(r *http.Request) string {
	if c, err := r.Cookie(auth.SessionCookie); err == nil {
		return c.Value
	}
	return ""
}

// setCookie is the one call site in this package that reaches
// http.SetCookie, so the Secure decision (invariant 49) is made in exactly
// one place rather than copied at every cookie this server issues.
// TestEveryCookieGoesThroughOneSecurePosture (web_test) requires that it stay
// the only one: a second call site would be a cookie -behind-tls never
// reaches.
//
// r.TLS != nil is true only when this process terminated the TLS connection
// itself. The documented deployment (-addr's own help text: put a proxy in
// front for TLS) never does that; this process then only ever sees plain
// HTTP on loopback and r.TLS is nil on every request, even though the
// browser's own connection to the proxy is HTTPS. -behind-tls (Server.
// behindTLS) is the operator's explicit statement that such a proxy is
// there, so a cookie is marked Secure on that fact alone rather than on
// what this process itself happened to see.
//
// A listener that is not loopback (exposed, invariant 110) marks every cookie
// Secure whatever -behind-tls says: the browser is on another machine, and a
// cookie that may travel in the clear is the thing this exists to prevent.
func (s *Server) setCookie(w http.ResponseWriter, r *http.Request, c *http.Cookie) {
	c.Secure = s.behindTLS || s.exposed || r.TLS != nil
	http.SetCookie(w, c)
}

func (s *Server) setSession(w http.ResponseWriter, r *http.Request, token string) {
	s.setCookie(w, r, &http.Cookie{
		Name:     auth.SessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   auth.SessionHours * 3600,
	})
}

// ----------------------------------------------------------------- handlers

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"ok":true}`)
}

// redirect writes the Location and nothing else.
//
// Not http.Redirect: for a GET it helpfully appends an HTML body
// ("<a href=...>Temporary Redirect</a>."), and the original's response has an
// empty body. The parity gate caught it on the first run against the golden
// master, which is the whole reason the gate exists.
func (s *Server) redirect(to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", to)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}
}

func (s *Server) intakeTemplate(w http.ResponseWriter, r *http.Request) {
	// Behind the login like everything else. The sample rows name real teams
	// and real platforms, which is the estate's own vocabulary and not
	// something to hand out for the asking.
	if s.guard(w, r) == nil {
		return
	}
	name := r.PathValue("name")
	var body string
	switch name {
	// budgets, and only budgets.
	//
	// There was a requests.csv here too, for an intake queue of questions
	// people had asked. No such table exists and none is planned, so the
	// template offered a shape for something nothing could receive: a download
	// that leads nowhere, which is worse than none, because somebody fills it
	// in and then looks for where it goes.
	case "budgets.csv":
		body = "platform,team,month,budget_usd\n" +
			"aws,sre-platform,2026-09,960\n" +
			"aws,ml,2026-09,820\n"
	default:
		http.Error(w, "unknown template", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	setDisposition(w, "attachment", name)
	fmt.Fprint(w, body)
}

// The stylesheet is embedded so the binary stays self-contained: one file to
// copy to a server, and no chance of a page rendering unstyled because an
// asset directory did not travel with it.
//
//go:embed assets/app.css
var styleSheet string

func (s *Server) styleCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	fmt.Fprint(w, styleSheet)
}

// -------------------------------------------------------------------- auth

// The sign-in and sign-up pages are the two surfaces the parity gate cannot
// capture, because the capture itself has to post to them to get a session.
// They are written for a person rather than for the golden master.
const authPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>CostCrew</title><link rel="stylesheet" href="/static/app.css"></head>
<body><main style="max-width:380px;margin:9vh auto;padding:0 20px">
<h1 style="font-size:27px;letter-spacing:-.02em;margin:0 0 8px">CostCrew</h1>
<p style="color:var(--ink-2);margin:0 0 22px">%s</p>
%s
%s
<form class="action" method="post" action="%s">
<input type="hidden" name="csrf" value="%s">
<div><label for="u">Name</label><input id="u" type="text" name="username" autocomplete="username" autofocus></div>
<div><label for="p">Password</label><input id="p" name="password" type="password" autocomplete="current-password"></div>
%s
<div class="row"><button type="submit">%s</button></div>
</form>
</main></body></html>
`

func (s *Server) authPage(w http.ResponseWriter, r *http.Request, signup bool) {
	msg := ""
	if m := r.URL.Query().Get("msg"); m != "" {
		msg = "<p class=\"msg\">" + htmlEscape(m) + "</p>"
	}
	token := s.au.CSRFToken(s.sessionToken(r))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if signup {
		code := ""
		if auth.SignupCode() != "" {
			code = `<div><label for="c">Joining code</label><input id="c" type="text" name="code"></div>`
		}
		fmt.Fprintf(w, authPage,
			"The first account created becomes the admin of this installation.",
			msg, "", "/signup", token, code, "Create account")
		return
	}
	fmt.Fprintf(w, authPage, "Sign in to the console.", msg, s.oidcLink(), "/login", token, "", "Sign in")
}

// signupOpen is auth.SignupOpen, and closed outright while an identity
// provider is configured: there, accounts are created by the provider's
// mapping, and an open form would be a second way in that the provider's
// offboarding never reaches. It matters most exactly when the provider demotes
// the last admin, which is when auth.SignupOpen alone would reopen the form to
// anybody who can reach the port.
func (s *Server) signupOpen() (bool, error) {
	if s.oidc != nil {
		return false, nil
	}
	return s.au.SignupOpen()
}

func (s *Server) signupPage(w http.ResponseWriter, r *http.Request) {
	open, err := s.signupOpen()
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	if !open {
		http.Redirect(w, r, "/login?msg="+urlQuery("registration is closed"), http.StatusSeeOther)
		return
	}
	s.authPage(w, r, true)
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	// Nobody has claimed this installation yet, so there is no account to sign
	// in with. Showing the form anyway is how a first run becomes a dead end.
	if n, err := s.au.Count(); err == nil && n == 0 && s.oidc == nil {
		http.Redirect(w, r, "/signup", http.StatusSeeOther)
		return
	}
	s.authPage(w, r, false)
}

func (s *Server) signupSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/signup?msg="+urlQuery("reload the page and try again"), http.StatusSeeOther)
		return
	}
	if !s.au.CSRFOK(s.sessionToken(r), r.PostFormValue("csrf")) {
		http.Redirect(w, r, "/signup?msg="+urlQuery("reload the page and try again"), http.StatusSeeOther)
		return
	}
	open, err := s.signupOpen()
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	if !open {
		http.Redirect(w, r, "/login?msg="+urlQuery("registration is closed"), http.StatusSeeOther)
		return
	}
	user := r.PostFormValue("username")
	ok, why, err := s.au.Register(user, r.PostFormValue("password"), r.PostFormValue("code"))
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Redirect(w, r, "/signup?msg="+urlQuery(why), http.StatusSeeOther)
		return
	}
	token, err := s.au.StartSession(strings.TrimSpace(user))
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	s.setSession(w, r, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/login?msg="+urlQuery("reload the page and try again"), http.StatusSeeOther)
		return
	}
	if !s.au.CSRFOK(s.sessionToken(r), r.PostFormValue("csrf")) {
		http.Redirect(w, r, "/login?msg="+urlQuery("reload the page and try again"), http.StatusSeeOther)
		return
	}
	authenticate := s.au.Authenticate
	if s.oidc != nil && s.oidc.Config().Only {
		authenticate = s.au.AuthenticateBreakGlass
	}
	u, why, err := authenticate(r.PostFormValue("username"), r.PostFormValue("password"))
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	if u == nil {
		http.Redirect(w, r, "/login?msg="+urlQuery(why), http.StatusSeeOther)
		return
	}
	token, err := s.au.StartSession(u.Username)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	s.setSession(w, r, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	_ = s.au.EndSession(s.sessionToken(r))
	s.setCookie(w, r, &http.Cookie{Name: auth.SessionCookie, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ------------------------------------------------------------------ helpers

func htmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func urlQuery(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, " ", "%20"), ";", "%3B")
}

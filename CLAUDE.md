# CLAUDE.md, working instructions for costcrew

## Read before you change anything

`parity/README.md` says what the parity gate measures now and what it no
longer does. `docs/stack-connection.md` says what this console writes into the
estate's shared records and what it deliberately does not.

### The specifications this file names are not in this repository

The invariants (`docs/invariants/`) cite documents like `C2-SPEC.md` and `DRIVER-WINDOW-SPEC.md`
by bare filename, 21 distinct ones, and none of them is here. Each was written
before its change, in the language of the request rather than of the code, and
each is the reason an invariant says what it says. **They live in
`TAIPANBOX/go-to-market-2026-09`, which is private**, so a reader outside the
organisation cannot open one. That is deliberate: they carry unpublished plans
and the reasoning behind them.

Nothing here depends on that access. Every invariant below is written to be
read on its own: what the property is, why it exists, usually the failure that
made it necessary, and the exact tests and `scripts/gates-have-teeth.sh` cases
that hold it. The specification adds the intent behind a change, never a fact
the invariant leaves out. To follow one change end to end without the
specification, read the invariant, then the tests it names, then the case the
harness plants against them.

Until 2026-09-03 those documents sat on one machine and were in no repository
at all, so every one of those citations led nowhere for anybody but their
author. `TestEveryDocumentThisRepositoryNamesCanBeFound` now holds the rule
that replaced that silence: a document named in this file or in `README.md` is
either in this repository, or it is a `*-SPEC.md` covered by this section. A
third kind, a name that is neither, is the rot this gate exists to catch.

## What this is

A FinOps analyst console in which a crew of agents does the work, and a person
reviews it. Rewritten from a Python version, now finished: the Python original
was deleted 2026-08-25, and `parity/captures/golden` is the only surviving
record of its HTTP surface (see `parity/README.md` for what that does and
does not prove).

Single static binary, pure-Go SQLite (`modernc.org/sqlite`), no build step, no
runtime to install, no network. Money is integer cents at every stored total.
One reader keeps a PER-CALL amount in a finer integer subunit first
(`money.Micros`, millionths of a unit, in `ai_calls.billed_microusd`) because
an LLM call is routinely worth a few tenths of a cent and a column that
rounds each one to cents before summing loses every one of them; the daily
total it derives is still rounded to cents, once, never per call. See
`money.Micros` and invariant 25.

## What this repository contributes, declared and proved

`components.json` at the root, and `internal/manifest` proves it. Same two
buckets as TAIPANBOX/vouchryx, where the shape was worked out, and the same
reason for being here rather than in estate-gates: the only thing that knows
which binaries a repository builds is the repository, so a component that was
FORGOTTEN is invisible from outside by construction.

Ten binaries. Six of them are in the published image (`checked.image` in
`components.json`, held to the Dockerfile by invariant 60) and four are tools
run from source; a binary built and not declared is invisible from outside,
which is exactly why the estate's own registry could not be the place this is
written.

**This one is configured by FLAGS**, unlike its neighbours. The two environment
variables it reads are not how a deployment wires it, so `checked.flags` is the
field that carries the surface.

**A `declared` entry with no `why` is refused.** Four of them here say things no
check can: that this console enforces nothing, that the event file NAME is the
integration because genaryx keys a read offset off the stem, that the whole
integration is off unless `-stack-events` is given, and that `-stack-passports`
and `-stack-owner` are a PAIR the console refuses to start without both of.
That last one was found by TAIPANBOX/stack-up starting it, not by reading it: a
dependency BETWEEN two flags is invisible to a reader of `flag.String` call
sites.

**The health check does not follow redirects, and that is the whole of whether
it checks anything.** Every guarded route here answers 303 to `/login`, and
`/login` is public and returns 200, so a following client turns "you may not be
here" into agreement. Measured: with `http.Get`, declaring `/board` as the
health path passed.

## Gates

```sh
go test ./...                        # 2213 tests, 33 packages
./scripts/gates-have-teeth.sh        # 1000 cases; needs a clean tree; TEETH_SHARD=i/N runs one of N shards
./scripts/teeth-shards-cover-every-case.sh  # the shards partition the cases: none missing, none twice; with no N, also what ci.yml runs and the plan
./scripts/teeth-plan.sh 8 [LOG...]  # remake scripts/teeth-shard-plan.tsv from the seconds in green teeth logs (CI logs work)
./scripts/ci-required-checks-wait-for-every-job.sh  # gate and teeth wait for every job, and are red when one is not green
./scripts/features-are-bound.sh      # 846 scenarios, both directions
./scripts/roles-are-bound.sh         # internal/crew/roles.yaml against the code and the roster, both ways
./parity/gate-has-teeth.sh parity/captures/golden
gofmt -l . && go vet ./...
govulncheck ./...                    # CI runs it, pinned at v1.8.0; reports only vulnerabilities the code can reach
staticcheck ./...                    # CI runs it, pinned at 2026.2.1, and refused PR #19 on two findings the list above never asked for; a staticcheck built for an older Go cannot read this module, so on such a machine CI is the only place it runs
```

The gates in this repo are Go tests rather than shell scripts, so
`gates-have-teeth.sh` mutates the PRODUCT and requires the test to go red.
Read its header before adding a case: two of its properties exist because Go
makes a silent pass easy, and one because a mutation that does not compile
fails `go test` with the same exit code as a caught fault.

What each change added to these counts: `docs/invariants/counts.md`.

## Invariants

**The text of invariant N is `docs/invariants/<N>.md`.** Below are only the titles. A title is not the rule: before changing
code, open every invariant the change can touch. Find them by the function, table or file you are about to change, then by
area below:

```sh
grep -lwF 'allocation.rule' docs/invariants/*.md
```

A new rule gets its own file, a line below and a check wherever it can be checked, in the same session (how:
`docs/invariants/README.md`). Long text does not come back into this file: `TestTheInvariantsAreIndexed` holds its size.
What nothing holds yet is listed in `docs/invariants/without-a-gate.md`.

### Accounts, rights and sessions

- 1 No route answers a stranger.
- 2 A viewer may read and export, and may write nothing.
- 3 Managing accounts is an admin's job, and it is a higher bar than acting.
- 4 Only the agent's owner, or an admin, manages an agent.
- 5 Every write route refuses a request without a valid CSRF token.
- 8 A right this console can grant has an explanation, and an explanation has a right.
- 10 Registration is open while nobody can administer this installation
- 49 A cookie is marked Secure when it actually needs to be, not only when this process happens to see the TLS handshake itself.
- 59 The HTTP edge: what every response carries, how much of a request is read, and how long the server waits on a peer.
- 61 A session token is never stored.
- 62 Every failed sign-in says the same thing.
- 63 The files this console owns are private to the account running it.
- 74 Sign-in through the organisation's identity provider believes nothing it has not checked, and the provider decides access at every sign-in.
- 75 With a provider configured, nobody registers through the form, and `-oidc-only` leaves a password only to the command line's break-glass account.
- 79 No cache keeps a page or a download of this console.
- 85 A month from the address bar is a bound parameter, never text in a query.
- 110 The console's defaults fail safe: prompt data is masked unless a person names `full`; a listener another machine can reach is refused unless TLS is in front or plain HTTP there is named; every cookie is Secure on such a listener; and the session key must be a plain file no other account can read.
- 113 Demo mode spends nothing.

### Money, spend and reconciliation

- 6 Spend is attributed by the owner recorded ON the charge
- 7 The same estate renders the same way every time.
- 13 Figures reconcile across pages.
- 20 A figure that mixes generated and real money says so.
- 24 A generated estate is never mixed with real money.
- 25 A per-call amount is never rounded before it is summed.
- 42 A Purchase row is never usage, and a commitment's coverage and utilisation are read from the store, never generated, once any real commitment exists.
- 69 The crew-cost KPI and the Results page state one figure of money found, and it is signed.
- 81 The reconciliation sets the provider's amount beside the gateway's sum for each day and model, and the gap is never absorbed.
- 87 A unit's name is judged by one function, wherever it is judged.
- 94 A unit, a team's business unit and a period are each named for what they are.
- 99 An amount too large for 64 bits is refused, never wrapped.

### Provider bills, usage and recommendations read from files

- 22 A connector is Built only if a reader is registered for it.
- 46 A provider's suggested budget never becomes this console's own budget figure.
- 67 A cloud provider's own bill reaches the crew as real money, to the cent, and never beside the generated estate.
- 68 A customer unit's spend is in the showback, one row per unit a person has ruled on, and a unit rule is a stamp.
- 80 A provider's own usage and cost are read from a folder, strictly, exactly and once, and the console never calls the provider for them.
- 86 The rightsizing, budget recommendation and SaaS seats readers count every refused row but name only the first twenty, and never follow a link, naming it instead.
- 95 Four sentences on the connector and reconciliation pages say what is true.
- 98 A Cloudability drop is the whole month to date, exact, in FOCUS 1.1 and laid out the way the ingress reads it, or it is not written.
- 112 Azure's own bill is read from its FOCUS export, and a month-to-date export's runs count the month once.
- 114 An empty export folder is nothing to read, and the yes to replace the generated estate is spent only on real spend.

### The gateway's export, prices and the AI desk

- 34 The AI desk's own figures are real, not generated, and a query against them reaches only `ai_calls`.
- 89 A call exported twice is counted once, and the copy kept is the one that names the credential.
- 90 A credential reads as a credential, a blocked call says why, and no page says the gateway reader is missing.
- 96 The Anthropic prices the console reserves with are the vendor's list rates, and no price row is left marked as never checked.
- 100 A call the gateway forwarded under identity warn mode is marked, with its spend, per agent, per team and per run.
- 101 A run names every model it used, each one's share of its spend, and how it ended.
- 102 Each gateway door is named as its own source when the input tells them apart, and "one source" is said when it does not.
- 103 A fallback-priced amount is shown apart from spend, never inside it, and personal data let through is named by kind and count, never by value.
- 104 The gateway's export folders are an input a launcher sets on the command line, read at start and on an interval, and every automatic import says what it read or why it read nothing.
- 105 A call's cost, real or worst case, is its tokens at their rates rounded to the nearest micro-unit, never truncated.
- 106 Two doors are two traces: a call_key match across the main folder and the OpenAI-wire folder is two calls, not one re-export, so `supersede` removes a row only when it was read through the same door as the file being imported.
- 115 The Bedrock door is a third gateway door, and the gateway's journal is set beside the AWS bill per agent, door, model and region, with the gap and the bill's lag; the gap is never absorbed.
- 116 An AI-desk anomaly's triage carries the gateway's own signals, so a runaway agent, a change of price, a misconfiguration and a key used from a new source can be told apart; they decide nothing, and wherever names may not go they are counts.
- 119 What an export did not carry stays unknown, never a zero; an estimate never joins billed tokens; and a charge with no call of its own is money, not a call.
- 120 The gateway's FOCUS 1.5 file is read call by call and gives the figures the default export gives: its rows are joined into calls, its cost is `EffectiveCost`, a call in both files is counted once, and a file of another shape is refused whole.
- 121 The cost per outcome is counted by runs: what every run with an outcome cost, failed ones included, over the runs that succeeded; a range while any run has no outcome; and never a number with no success.
- 122 The cache hit rate counts only the calls that carry cache data, and says how many do not; an outcome by model is not shown over fewer than 30 runs.
- 123 A run shows its cost by component, with what the gateway measured, what is an estimate and what is allocated from the cloud bill each apart and each labelled, and the allocated money equal to the bill's to the micro-dollar.
- 124 A measure meets its target, misses it or has no verdict, and the two reasons for no verdict are said apart.

### Live model calls, the ceiling and what a run cost

- 16 A deliverable says whether a person's money bought it.
- 17 A run cannot walk past its ceiling by running things at once.
- 18 What the console says a run cost is what the run cost.
- 31 No clock-driven run spends without the console's switch AND the ceiling, both a person's act.
- 32 A live model call, from either binary, goes through exactly one door.
- 44 The number a person reads before setting `-ceiling` is the number a live run will actually reserve.
- 51 The charge a run records is the gateway's own settlement of each call, and the estimate is only ever the reservation.
- 54 A live model call goes through the gateway that fronts its engine's wire, or is refused. With any gateway configured it is never sent direct.
- 55 A task the gateway stopped keeps the charge of every round the gateway settled.
- 64 The console makes no outbound call of its own; `deliver.Call` is the one route, and only behind `-gateway`.
- 65 Every gateway call names the person it spends for, and a task whose analyst has no owner is refused rather than sent with an empty chain.
- 66 A task a person blocks while its call is in flight does not get its deliverable, and the call it already paid for is still recorded.
- 72 A call on the local engine reaches an address the operator typed, or the OpenAI-shaped gateway in front of it, or nothing.
- 73 A run on the local engine is bounded in tokens when money cannot bound it, and a round the server did not measure is counted at its worst case.
- 82 What a thinking model generated is counted as output, whichever way its server splits the count.
- 84 A run on the local engine sends the operator's server no more tasks at once than the operator said it answers, one by default, and a later round's prompt is never counted below the round before it.
- 93 The local engine is costcrew-run's, and a local run is measured in tokens where money measures nothing.

### Prompts, pseudonyms and typed hints

- 26 A tool is called only under a right the analyst holds, and a query reaches only the charges.
- 30 Memory is appended last, and the cap cuts from the end, so memory is always what yields first, never the anomaly, the series, the drivers, the team's month or the last posted explanation that precede it.
- 70 A model is sent only what the installation's `-prompt-data` setting allows, and the setting is a closed vocabulary.
- 71 A pseudonym is stable, readable, private to the installation and reversible, and an answer is put back into real names exactly once.
- 76 A typed hint from typryx is a suggestion that decides nothing, and only the fields its template names leave.
- 77 With typryx unset nothing changes, and typryx is the console's third door, opened at start and never by a page.
- 88 The example pseudonym a prompt shows the model has a shape no real pseudonym can take, and a draft that repeats it keeps it as written.
- 91 The prompt-data setting is shown where a person types, and a refused plan-ask says whether it was paid for.
- 92 The typed hint is on the task it informs, and its panel says what was sent.

### Crew, roles, supervisor and decisions

- 21 A skill on the roster is a skill this console can back with rights, and the hire form offers exactly that set.
- 23 A role decides what its job description lists, and nothing else.
- 27 An analyst's deliverable ends in options, never an action; a stamp is what applies one, and options in the SAME deliverable are alternatives, never independent actions.
- 33 The supervisor's own model answer is validated against the deterministic plan and the roster before it is ever shown, and a refused answer is shown WHOLE with the reason, never partially applied.
- 45 A role family's own reads promise is backed by a right the console actually grants.
- 53 The supervisor selects among the analysts' own options inside `T.anomaly`; the owner is asked for key decisions and for what reaches people, not for every option an analyst offers.
- 56 The thresholds that bound the crew's authority are the ones the owner decided, and a threshold's provenance is one of three markers.
- 57 Every analyst family names, in a closed list, what it decides alone and what it hands up, or says in writing why a list is empty; and the never list carries the clause the runner enforces.
- 58 An admin may answer a decision addressed to somebody else, and it is never silent.
- 108 An option tied to an anomaly is judged on the excess the anomaly recorded, and an option whose figure disagrees with that excess is carried to the owner, never applied by the supervisor.
- 109 Every agent this console names sits under the costcrew path of its trust domain, so one gateway key bound to that path covers the crew and nothing else of the domain.

### The desks' work: anomalies, KPIs, chargeback, forecast

- 35 A chargeback period's close carries real weight now: the packet the chargeback analyst reads is built from the SAME allocation this console renders on its own pages, `allocation.rule` is refused without a structured target naming which rule and method, and applying `period.close` queues the statements rather than only freezing a number.
- 36 A refused KPI in the executive pack reads as a refusal, never as a zero, and explainer.publish is no longer text only.
- 37 The owner of an anomaly's team is told the moment its explanation is posted, never before and never invented, and the queue measures how long that actually takes.
- 38 The optimizer's own packet ranks its recommendations by saving, never by the size string, and names the risk a short lookback carries.
- 39 A renewal calendar is read from what a vendor actually said, never guessed, and the negotiation it prepares for stays outside the console.
- 40 A data-quality finding that crosses a threshold can stop a desk's whole crew, and only a person starts it again.
- 41 A registered driver moves the projection by its own measured effect, not by being blended into the plain run rate, and a frozen forecast remembers which drivers it already knew about.
- 43 A driver written from an option carries the window the option named, never the wall clock.
- 47 A refused KPI on the leadership page reads as a refusal, never as a zero, and the page carries no control.
- 97 An announced decision is judged as a step, the owner alone closes it, and no detection pass deletes a raised anomaly.

### Journal, records and what pages say

- 9 An attestation is never invented.
- 12 The journal is a chain, and the audit page says where it broke rather than that it is broken.
- 19 Nothing may move the sidebar under the cursor.
- 50 Every wire type this console declares is emitted with a severity the shared envelope accepts.
- 78 What a download carries is data: never markup in a Markdown file, never a formula in a CSV, and never a second parameter in its file name.

### Seeded estates, fixtures and the bench

- 11 Starting the console twice changes nothing the second time.
- 28 A fixture driver carries its desk in `Source`, the field every reader filters on.
- 29 A bench never hands an analyst the answer it is about to be scored against, and it never writes the thing it measures.
- 117 A second seeded estate, the meridian bank, is chosen at start and held to the scenario it is built from; the default estate is unchanged by it.

### Tests, gates, documents and releases

- 14 Every scenario in `features/` names a test, and every name is real.
- 15 Every gate can go red.
- 48 A document this repository names is a document a reader can reach.
- 52 A release has both SBOM files before it attests and publishes them.
- 60 The image holds every binary a deployment runs, and its base images are named by digest.
- 83 No tracked file quotes the owner or attributes a decision to him by name.
- 107 The teeth shards are a partition of the teeth cases: every case runs in exactly one shard, no shard is empty, and the shard count the workflow starts is the one that was checked.
- 111 The two required checks, `gate` and `teeth`, are jobs that wait for the jobs doing the work, and are red unless every one of them passed.
- 118 CLAUDE.md carries every invariant by number and title, and the text lives in one file per invariant.

## Standing rule

Anything written here that is not marked `@decided` or `@measured` is `@claude`:
my reading, and re-checkable. Before writing that an invariant is held, open
the check and confirm it asserts what the sentence says. Invariant 5 said
"every write route" for a long time while one route of thirty-three was
covered, and the sentence was written before anybody counted.

## Conventions

- Comments say WHY, and name the failure that made the line necessary. Most of
  this codebase's comments are a record of something that went wrong once.
- A page states its own limits: what a figure does not include, what a gate
  does not cover, what a number is not comparable to.
- Report the slack, not the verdict. "It fits" once hid 18px.

## Coverage floor

Total test coverage measured in CI may not fall below the number in `.coverage-floor`, and that number may only rise: it was set to the first CI measurement minus one point, and is raised when coverage rises. The goal is 90% (the `# target:` line in that file); the floor is raised towards it, and the job summary prints the total, the slack above the floor and the gap to the target. *(gate: `scripts/coverage-floor.sh check` and `ratchet` in CI; teeth cases in `scripts/gates-have-teeth.sh`)*

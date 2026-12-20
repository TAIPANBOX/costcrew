# CLAUDE.md, working instructions for costcrew

## Read before you change anything

`parity/README.md` says what the parity gate measures now and what it no
longer does. `docs/stack-connection.md` says what this console writes into the
estate's shared records and what it deliberately does not.

### The specifications this file names are not in this repository

Invariants below cite documents like `C2-SPEC.md` and `DRIVER-WINDOW-SPEC.md`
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
go test ./...                        # 2037 tests, 33 packages
./scripts/gates-have-teeth.sh        # 729 cases; needs a clean tree; TEETH_SHARD=i/N runs one of N shards
./scripts/teeth-shards-cover-every-case.sh  # the shards partition the cases: none missing, none twice; with no N, also what ci.yml runs and the plan
./scripts/teeth-plan.sh 8 [LOG...]  # remake scripts/teeth-shard-plan.tsv from the seconds in green teeth logs (CI logs work)
./scripts/ci-required-checks-wait-for-every-job.sh  # gate and teeth wait for every job, and are red when one is not green
./scripts/features-are-bound.sh      # 746 scenarios, both directions
./scripts/roles-are-bound.sh         # internal/crew/roles.yaml against the code and the roster, both ways
./parity/gate-has-teeth.sh parity/captures/golden
gofmt -l . && go vet ./...
govulncheck ./...                    # CI runs it, pinned at v1.8.0; reports only vulnerabilities the code can reach
staticcheck ./...                    # CI runs it, pinned at 2026.2.1, and refused PR #19 on two findings the list above never asked for; a staticcheck built for an older Go cannot read this module, so on such a machine CI is the only place it runs
```

Invariant 117 (a second seeded estate, the meridian bank, chosen with `-estate` / `COSTCREW_ESTATE`, held to its scenario) added 18 tests (`internal/world/meridian_test.go`, 8; `internal/detect/scored_meridian_test.go`, 1; `internal/anomaly/meridian_test.go`, 1; `internal/finops/outcomes_test.go`, 2; `internal/history/meridian_test.go`, 1; `internal/estate/checkname_test.go`, 2; `internal/connectors/estatecalls_test.go`, 1; `internal/crew/owners_meridian_test.go`, 1; `cmd/costcrew/meridian_test.go`, 1), 5 `gates-have-teeth.sh` cases (5 `fail`), 11 scenarios (`features/a-second-estate-a-bank.feature`, new), one flag and its environment twin and no route: 2017 -> 2037 tests by `grep -c '^func Test'` (the block's 2017 was measured before main's last merges), 724 -> 729 cases, 735 -> 746 scenarios.

Invariant 116 (an AI-desk anomaly's triage carries the gateway's own signals: a runaway agent, a change of price, a misconfiguration and a key used from a new source told apart; counts alone wherever names may not go) added 27 tests (`internal/finops/spend_signals_test.go`, 12; `internal/finops/spend_signals_review_test.go`, 10; `internal/deliver/spend_signals_test.go`, 4; `internal/typryx/spend_signals_test.go`, 1), 21 `gates-have-teeth.sh` cases (20 `fail`, 1 `pass`), 26 scenarios (`features/the-gateways-signals-for-an-ai-anomaly.feature`, new), one section header on invariant 70's inventory and no route: 1990 -> 2017 tests, 33 packages unchanged, 703 -> 724 cases, 709 -> 735 scenarios (measured after merging invariant 115).

Invariant 115 (the Bedrock door is a third gateway door; the gateway's journal is set beside the AWS bill, CUR 2.0, per agent, door, model and region, with the gap and the bill's lag) added 24 tests (`internal/connectors/awscur_test.go`, 16; `internal/connectors/tokenfusefocus_bedrock_door_test.go`, 4; `internal/web/aws_reconciliation_test.go`, 4), 22 `gates-have-teeth.sh` cases (21 `fail`, 1 `pass`) and three existing cases retargeted at the door loop that replaced the OpenAI-wire door's own code, 23 scenarios (`features/the-gateways-journal-against-the-aws-bill.feature`, new), one fixture (`internal/connectors/testdata/tokenfuse-focus-bedrock-door-2026-12-10.csv`, synthetic), one flag and its environment twin (`-focus-dir-bedrock`, `COSTCREW_FOCUS_DIR_BEDROCK`) and two GET routes (`/reconciliation/aws`, `/export/reconciliation-aws.csv`): 1966 -> 1990 tests, 33 packages unchanged, 681 -> 703 cases, 686 -> 709 scenarios. The connector catalogue is 19 entries, 14 built and 5 documented. One existing test (`TestAnUnreadableSecondFolderIsNamedAsTheDoors`) required exactly two inputs on the gateway connector; it now requires at least two, the OpenAI-wire folder second and optional, which is the property it named.

Invariants 112 and 113 (Azure Cost Management's FOCUS export read, newest export run per period only; demo mode refuses the plan-ask before any call) added 26 tests (`internal/connectors/azurefocus_test.go`, 22; `internal/web/demo_mode_test.go`, 2; `tools/run/demo_mode_test.go`, 1; `internal/manifest/demo_typryx_test.go`, 1), 23 `gates-have-teeth.sh` cases (22 `fail`, 1 `pass`), 26 scenarios (`features/azure-focus.feature` and `features/demo-mode-spends-nothing.feature`, both new), one fixture (`internal/connectors/testdata/azure-focus-1-2-preview-sample.csv`) and no route: 1861 -> 1887 tests (measured after merging invariant 114 from `main`), 32 packages unchanged, 658 -> 681 cases, 660 -> 686 scenarios, measured on this branch with the three commands this block already names. The connector catalogue is 18 entries, now 13 built and 5 documented.

Invariant 114 (an empty export folder is nothing to read; the yes to replace the generated estate is spent only on real spend) added 12 tests (`internal/connectors/focus_empty_and_replace_test.go`, 9; `internal/estate/seed_after_import_test.go`, 3) and rewrote two in place that asserted the defect (`TestHostileInput`'s "an empty folder"; `tools/cloudability`'s "a folder with nothing to read", whose drop is still refused, now for the empty month), 8 `gates-have-teeth.sh` cases (7 `fail`, 1 `pass`), 10 scenarios (`features/an-empty-export-folder-and-no-spend.feature`, new) and no route: 1849 -> 1861 tests (`origin/main` measures 1849 by the same command; the 1848 this block carried was one behind), 32 packages unchanged, 650 -> 658 cases, 650 -> 660 scenarios, measured on this branch with the three commands this block already names.

Invariant 110 (the prompt data default is masked, a listener another machine can reach is refused without TLS or `-insecure-http`, every cookie on such a listener is Secure, and `.session-secret` must be a plain file this account owns at 0600, or root's at 0640) added 25 tests (`internal/web/listen_test.go`, 3; `cmd/costcrew/listen_test.go`, 2; `internal/auth/session_secret_test.go`, 6; `internal/auth/keyfile_internal_test.go`, 10; `internal/auth/keyfile_unix_internal_test.go`, 2; `internal/deliver/promptdata_default_test.go`, 2), 12 `gates-have-teeth.sh` cases (11 `fail`, 1 `pass`), 17 scenarios (`features/safer-defaults.feature`, new), and no route: 1820 -> 1845 tests, 32 packages unchanged, 622 -> 634 cases, 629 -> 646 scenarios, measured on this branch with the three commands this block already names. Two existing tests were rewritten in place because they asserted the superseded default (`TestTheConsoleWithNothingSetIsFullAndMakesNoKey`, now `...IsMaskedAndSaysItIsTheDefault`, and `TestThePromptDataEnvironmentVariableBacksTheFlagDefault`).

Invariant 104 (the gateway's export folders are an input a launcher sets on
the command line, read at start and on an interval) added 7 tests
(`internal/connectors/focusinput_test.go`, 4; `cmd/costcrew/focus_test.go`,
3), 8 `gates-have-teeth.sh` cases (7 `fail`, 1 `pass`), 5 scenarios
(`features/a-launcher-sets-the-gateways-export.feature`, new), four console
flags and two environment variables (declared in `components.json`) and no
route: 1642 -> 1649 tests, 32 packages unchanged, 593 -> 601 cases, 606 ->
611 scenarios, measured on this branch with the three commands this block
already names.

Invariant 103 (a fallback-priced amount is shown apart from spend, and
personal data let through is named by kind and count) added 15 tests
(`internal/connectors/tokenfusefocus_pricebasis_test.go`, 6;
`internal/finops/price_basis_test.go`, 5;
`internal/deliver/ai_desk_price_basis_test.go`, 1;
`internal/web/price_basis_page_test.go`, 3), 18 `gates-have-teeth.sh` cases
(17 `fail`, 1 `pass`), 8 scenarios
(`features/a-fallback-price-and-pii-are-shown-apart.feature`, new) and no
route: 1627 -> 1642 tests, 32 packages unchanged, 575 -> 593 cases, 598 ->
606 scenarios, measured on this branch with the three commands this block
already names.

Invariant 102 (each gateway door is named as its own source when the input
tells them apart, and "one source" is said when it does not) added 9 tests
(`internal/connectors/tokenfusefocus_doors_test.go`, 4;
`internal/finops/doors_test.go`, 2; `internal/web/gateway_doors_page_test.go`,
3), 10 `gates-have-teeth.sh` cases (9 `fail`, 1 `pass`), 5 scenarios
(`features/each-gateway-door-is-its-own-source.feature`, new), one optional
connector input and no route: 1618 -> 1627 tests, 32 packages unchanged, 565
-> 575 cases, 593 -> 598 scenarios, measured on this branch with the three
commands this block already names.

Invariant 101 (a run names every model it used, each one's share of its
spend, and how it ended) added 6 tests (`internal/finops/runs_test.go`, 3;
`internal/finops/runs_share_test.go`, 1; `internal/web/ai_runs_page_test.go`,
2), 9 `gates-have-teeth.sh` cases (8 `fail`, 1 `pass`), 6 scenarios
(`features/a-run-names-every-model-it-used.feature`, new) and one read-only
route, `GET /ai/runs`: 1612 -> 1618 tests, 32 packages unchanged, 556 -> 565
cases, 587 -> 593 scenarios, measured on this branch with the three commands
this block already names.

Invariant 100 (a call the gateway forwarded under identity warn mode is
marked, with its spend, per agent, per team and per run) added 15 tests
(`internal/connectors/tokenfusefocus_identity_test.go`, 5;
`internal/finops/ai_identity_warn_test.go`, 6;
`internal/deliver/ai_desk_identity_warn_test.go`, 1;
`internal/web/ai_identity_warn_page_test.go`, 3), 10 `gates-have-teeth.sh`
cases (9 `fail`, 1 `pass`), 7 scenarios
(`features/identity-warn-is-marked.feature`, new) and no route: 1597 -> 1612
tests, 32 packages unchanged, 546 -> 556 cases, 580 -> 587 scenarios,
measured on this branch with the three commands this block already names.

Invariants 98 and 99 (a Cloudability drop is the whole month to date, exact,
in FOCUS 1.1 and laid out the way the ingress reads it, or it is not written;
an amount too large for 64 bits is refused, never wrapped) added 18 tests
(`tools/cloudability`, 16, a new package; `internal/connectors/tokenfusefocus_load_test.go`,
1; `internal/money/money_test.go`, 1), 20 `gates-have-teeth.sh` cases (18
`fail`, 2 `pass`), 10 scenarios (`features/cloudability-drop.feature`, new),
one binary in the image (`costcrew-cloudability`, declared in
`components.json`) and no route: 1579 -> 1597 tests, 31 -> 32 packages,
526 -> 546 cases, 570 -> 580 scenarios, re-measured after merging
`origin/main` at `f761264` (#127, invariant 97) with the three commands this
block already names. Written as 96 and 97; renumbered to 97 and 98 when #125
took 96, and to 98 and 99 when #127 took 97.

Invariant 96 (the two Anthropic price rows are the vendor's list rates and
no row is marked as never checked) added 2 tests
(`internal/engines/prices_test.go`, new), 4 `gates-have-teeth.sh` cases (3
`fail`, 1 `pass`) and 2 scenarios
(`features/anthropic-prices-are-the-vendors.feature`, new), and no route:
1527 -> 1529 tests, 31 packages unchanged, 522 -> 526 cases, 553 -> 555
scenarios, re-measured on this branch with the three commands this block
already names.

Invariant 95 (the reconciliation page states its exact-model-name limit; the
usage connectors are listed as folders; the TokenFuse connector asks for a
path and links to /ai) added 3 tests (`internal/web/small_text_test.go`), 5
`gates-have-teeth.sh` cases (4 `fail`, 1 `pass`) and 3 scenarios
(`features/small-text-2026-10-08b.feature`, new), and no route: 1524 -> 1527
tests, 31 packages unchanged, 517 -> 522 cases, 550 -> 553 scenarios,
re-measured on this branch with the three commands this block already names.

Invariant 94 (a unit's page names its stamped business unit; /teams lists
the customer units and says "Business unit"; the chargeback units panel names
its period) added 3 tests (`internal/web/units_and_teams_test.go`), 5
`gates-have-teeth.sh` cases (4 `fail`, 1 `pass`) and 3 scenarios
(`features/units-and-teams.feature`, new), and no route: 1521 -> 1524 tests,
31 packages unchanged, 512 -> 517 cases, 547 -> 550 scenarios, re-measured on
this branch with the three commands this block already names.

Invariant 93 (the local engine's readiness is costcrew-run's and its flags
are named; the engines page counts its catalogue; the forms name engines; a
local run's tokens reach the task page and the card; the live mark says what
wrote a deliverable) added 8 tests (`internal/engines/local_test.go`, 3;
`tools/run/local_tokens_task_test.go`, 1;
`internal/web/local_engine_truthful_test.go`, 4) and rewrote two in place
that asserted the defect (`TestCheckReadsTheLocalEndpointFromTheEnvironment`,
`TestTheHireFormOffersTheCatalogue`), 9 `gates-have-teeth.sh` cases (8
`fail`, 1 `pass`) and 6 scenarios (`features/local-engine-truthful.feature`,
new), and no route: 1513 -> 1521 tests, 31 packages unchanged, 503 -> 512
cases, 541 -> 547 scenarios, re-measured on this branch with the three
commands this block already names.

Invariant 92 (the typed hint on the task page; typryx's answer id, the
fields sent and the count held back on the anomaly's panel; no "typryx saw"
sentence where nothing was sent) added 5 tests
(`internal/typryx/pass_fields_test.go`, 1;
`internal/web/typryx_hint_task_test.go`, 4), 6 `gates-have-teeth.sh` cases
(5 `fail`, 1 `pass`) and 4 scenarios
(`features/typed-hint-on-the-task.feature`, new), and no route: 1508 -> 1513
tests, 31 packages unchanged, 497 -> 503 cases, 537 -> 541 scenarios,
re-measured on this branch with the three commands this block already names.

Invariant 91 (/engines and /sprint/plan show the -prompt-data setting and
say the typed goal is withheld under masked and aggregates; a plan-ask's
refusal says whether the call was refused before it was made, failed, or was
paid for and had its answer refused) added 4 tests
(`internal/web/promptdata_shown_test.go`), 5 `gates-have-teeth.sh` cases
(4 `fail`, 1 `pass`) and 3 scenarios (`features/prompt-data-shown.feature`,
new), and no route: 1504 -> 1508 tests, 31 packages unchanged, 492 -> 497
cases, 534 -> 537 scenarios, re-measured on this branch with the three
commands this block already names.

Invariant 90 (/ai and the AI desk read a credential as a credential, carry
the gateway's reason for every block, point at the gateway connector, and
never link a gateway agent id to a /staff card) added 8 tests
(`internal/finops/ai_credentials_test.go`, 3;
`internal/deliver/ai_desk_reasons_test.go`, 1;
`internal/web/ai_credentials_page_test.go`, 4), 9 `gates-have-teeth.sh`
cases (8 `fail`, 1 `pass`), 6 scenarios (`features/ai-desk-credentials.feature`,
new) and two fixtures (`internal/connectors/testdata/tokenfuse-focus-1.7.0-2026-10-07.csv`
and its pre-1.7.0 twin), and no route: 1496 -> 1504 tests, 31 packages
unchanged, 483 -> 492 cases, 528 -> 534 scenarios, re-measured on this branch
with the three commands this block already names.

Invariant 89 (a re-export of the same gateway calls supersedes the earlier
rows; TokenFuse 1.7.0's key and block reason are kept; the connector page
shows what the last import read) added 7 tests
(`internal/connectors/tokenfusefocus_reexport_test.go`, 6;
`internal/web/connector_last_import_test.go`, 1), 8 `gates-have-teeth.sh`
cases (7 `fail`, 1 `pass`) and 6 scenarios
(`features/ai-spend-re-export.feature`, new), and no route: 1489 -> 1496
tests, 31 packages unchanged, 475 -> 483 cases, 522 -> 528 scenarios,
re-measured on this branch with the three commands this block already names.

Invariants 85 to 88 (a month from the address bar is a bound parameter; the
rightsizing, budget recommendation and SaaS seats readers bound their refusal
list and name a link they did not follow; one rule for a unit's name; an
example pseudonym no team can draw) added 11 tests
(`internal/web/drill_period_test.go`, 3;
`internal/connectors/csvreaders_bounds_test.go`, 3;
`internal/crew/unitname_once_test.go`, 1;
`internal/plainname/plainname_test.go`, 2, a new package;
`internal/deliver/promptdata_example_test.go`, 2), 14 `gates-have-teeth.sh`
cases (10 `fail`, 4 `pass`; one older case retargeted at the file its line
moved to) and 4 scenarios (`features/small-defects-2026-10-08.feature`, new),
and no route: 1478 -> 1489 tests, 30 -> 31 packages, 461 -> 475 cases,
518 -> 522 scenarios, re-measured after merging origin/main at 1994dec
(#114, invariant 84) with the three commands this block already names.

Invariant 84 (a run on the local engine sends the operator's server no more
tasks at once than `-local-parallel`, one by default; `-only` says the named
task's own reason; a later round's prompt is never counted below the round
before it) added 12 tests (`tools/run/local_parallel_test.go`, 8;
`tools/run/local_prompt_floor_test.go`, 3; `internal/deliver/local_test.go`,
1), 12 `gates-have-teeth.sh` cases (10 `fail`, 2 `pass`) and 8 scenarios
(`features/local-server-capacity.feature`, new), one flag on `costcrew-run`
(`-local-parallel`, declared in `components.json`) and no route: 1466 ->
1478 tests, 30 packages unchanged, 449 -> 461 cases, 510 -> 518 scenarios,
re-measured after merging main through invariant 83 (#112) with the three
commands this block already names.

Invariant 83 (no tracked file quotes the owner or attributes a decision to
him by name) added 3 tests (`internal/manifest/no_owner_quotes_test.go`), 5
`gates-have-teeth.sh` cases (4 `fail`, 1 `pass`) and 3 scenarios
(`features/no-owner-quotes.feature`, new), and no route: 1463 -> 1466 tests,
444 -> 449 cases, 507 -> 510 scenarios, 30 packages unchanged, measured on
this branch with the three commands this block already names. It also
rewrote, without changing what any of them checks, 72 provenance markers
carrying the owner's name in 54 files, every Ukrainian sentence of his in
scenario headers, Go comments, `roles.yaml`, the stylesheet and two scripts,
and the five frozen parity captures that carried the marker as a driver's
source (through `parity mutate`, so their sha256 and the manifest digest
stay consistent).

Invariants 80 and 81 (a provider's own usage and cost, read from a folder;
the reconciliation against the gateway's rows) added 45 tests
(`internal/connectors/providerusage_test.go`, 13;
`internal/connectors/providerusage_shapes_test.go`, 7;
`internal/connectors/reconcile_test.go`, 9;
`internal/web/reconciliation_test.go`, 6; `tools/usage/main_test.go`, 10, a
new package), 16 `gates-have-teeth.sh` cases (14 `fail`, 2 `pass`) and 18
scenarios (`features/provider-usage-reconciliation.feature`, new), and two GET
routes (`/reconciliation`, `/export/reconciliation.csv`) and no write route:
1418 -> 1463 tests, 29 -> 30 packages, 428 -> 444 cases, 489 -> 507
scenarios, 60 -> 62 GET routes and no write route added, re-measured after
merging origin/main at 20e3fa0 (#108) with the three commands this block
already names. The CSV export goes through invariant 78's `writeCSV`, which
landed while this was open, so its formula guard is that invariant's. The prompt-data gate's fixture (`internal/promptfixture`)
imports both provider-usage fixture folders and classifies the two new
tables' text columns, so `TestEveryTextColumnIsClassified` measures them. One binary
(`costcrew-usage`, in the image) and one catalogue entry (`openai-usage`)
were added; `anthropic-usage` went from documented to built.

Invariant 82 (a thinking model's reasoning is counted as output, whichever
way an OpenAI-shaped server splits the count) added 5 tests
(`internal/deliver/reasoning_usage_test.go`, 2;
`internal/deliver/openai_usage_test.go`, 1;
`tools/run/reasoning_usage_test.go`, 2), 4 `gates-have-teeth.sh` cases (3
`fail`, 1 `pass`) and 4 scenarios (`features/thinking-model-tokens.feature`,
new), and no route: 1368 -> 1373 tests, 28 packages unchanged, 407 -> 411
cases, 468 -> 472 scenarios, re-measured on this branch after merging
`main` past #104, with the commands this block names.

Invariants 74 and 75 (sign-in through the organisation's identity provider
with OpenID Connect; registration closed and passwords kept only for the
command line's break-glass account while one is configured) added 44 tests
(`internal/sso/sso_test.go`, 19; `internal/sso/client_internal_test.go`, 2;
`internal/auth/external_test.go`, 11; `internal/web/oidc_test.go`, 12), one
package (`internal/sso`), 25 `gates-have-teeth.sh` cases (23 `fail`, 2
`pass`, and one existing egress case's expectation widened to the two doors),
15 scenarios (`features/sign-in-through-the-identity-provider.feature`, new)
and two GET routes (`/login/oidc`, `/login/oidc/callback`), no write route:
998 -> 1042 tests, 20 -> 21 packages, 196 -> 221 cases, 325 -> 340
scenarios, 58 -> 60 GET routes, re-measured on this branch with the three
commands this block already names. Two new dependencies,
`github.com/coreos/go-oidc/v3` and `golang.org/x/oauth2`.

Test coverage of the five tools that had none and of `internal/spiffe` (no
invariant, no behaviour change, no route and no scenario: a scenario would have
been back-derived from the code, which this file's invariant 14 refuses) added
73 tests (`tools/parity`, 23; `tools/stack`, 17; `tools/enforce`, 13;
`tools/idryxsource`, 8; `internal/spiffe`, 7; `tools/recon`, 5) and 32
`gates-have-teeth.sh` cases (26 `fail`, 6 `pass`, five or six per package): 993
-> 1066 tests, 20 -> 26 packages with tests, 192 -> 224 cases, re-measured on
this branch with the commands this block names. Coverage, `go test ./...
-coverpkg=./... -coverprofile`, whole module 77.9% -> 82.6% of 16,318
statements; `tools/parity` 0% -> 94.6%, `tools/stack` 0% -> 96.4%,
`tools/enforce` 0% -> 98.7%, `tools/idryxsource` 0% -> 95.7%, `tools/recon` 0%
-> 97.9%, `internal/spiffe` 0% -> 94.4% (per package, own tests only). Each
`main()` became a one-line wrapper over `run(args, stdout, stderr) int` so a
test reads what a person would read; `enforce` and `idryxsource` declare their
flags through the package-level `flag.String` calls on a fresh `CommandLine`,
the shape `internal/manifest` reads `components.json` against and
`tools/bench/main.go` already documents. What `internal/spiffe` leaves
uncovered: the branch where the Workload API answers and then issues no SVID,
which the library's own source makes unreachable through a real agent.

Invariants 78 and 79 (what a download carries is data; no cache keeps a
page or a download), with the unit team page, idryxsource's empty tools list,
`spiffe.Close` under its lock and the parity tool's usage and audit-hash
scrub, and the plan-ask's refusal for a local supervisor and the
engines page's families (once #102 had landed the local engine) beside
them, added 22 tests (`internal/web/exports_are_data_test.go`,
3; `internal/web/no_store_test.go`, 4; `internal/web/download_internal_test.go`,
3; `internal/connectors/tokenfusefocus_bounds_test.go`, 3;
`internal/spiffe/close_test.go`, 3; `tools/idryxsource/entry_test.go`, 2;
`tools/parity/main_flags_test.go`, 2; `internal/web/local_engine_page_test.go`,
2), 20 `gates-have-teeth.sh` cases (17 `fail`, 3 `pass`) and 22 scenarios (`features/downloads-are-data.feature`,
`features/no-store.feature`, `features/links-and-tools-tell-the-truth.feature`,
all new), and no route: 1346 -> 1368 tests, 387 -> 407 cases, 446 -> 468
scenarios, 28 packages with tests, 60 GET routes and the write routes
unchanged, re-measured on this branch after merging main at e6e6118 with the
three commands this block already names. `go test -cover` per package
against main at 2498e58: `internal/web` 86.5% -> 86.6%, `internal/connectors` 87.9%
-> 88.0%, `internal/spiffe` 94.4% -> 95.7%, `tools/idryxsource` 95.7% ->
95.7%, `tools/parity` 94.6% -> 94.6%. CI's race step gained
`./internal/spiffe/...`.

Invariants 76 and 77 (a typed hint from typryx decides nothing and only
the template's fields leave; with typryx unset nothing changes, and typryx is
the console's third door, opened at start and never by a page) added 45
tests (`internal/typryx`, 24, new package; `internal/anomaly/hint_test.go`, 4;
`internal/deliver/hint_test.go` and `hint_golden_test.go`, 5;
`internal/web/typryx_hint_test.go` and `egress_test.go`, 4;
`tools/run/hint_test.go`, 5; `internal/manifest/typryx_start_test.go`, 3),
17 `gates-have-teeth.sh` cases (15 `fail`, 2 `pass`) and 17 scenarios
(`features/typed-hint.feature`, new), one wire type (`anomaly_hinted`) and no
route. Measured after merging `main` through invariant 82 (#110):
1373 -> 1418 tests, 28 -> 29 packages, 411 -> 428 cases, 472 -> 489
scenarios, GET and write routes unchanged, with the three commands this block
already names. The hint section joined invariant 70's header inventory and
its six text columns `promptfixture.Classes`. The existing case `egress: a package the console imports
starts building requests` had its expected words widened to the three doors.

Invariants 61 to 64 (a session token is never stored; every failed sign-in
says the same thing; the console's own files are private; the console's
egress is gated) added 25 tests (`internal/auth/session_hash_test.go`, 7;
`internal/auth/lockout_test.go`, 4; `internal/store/permissions_test.go`, 6;
`internal/store/permissions_internal_test.go`, 1;
`internal/stack/shared_files_test.go`, 1; `internal/web/login_uniform_test.go`,
1; `internal/web/egress_test.go`, 5), 26 `gates-have-teeth.sh` cases (22
`fail`, 4 `pass`) and 25 scenarios (`features/auth-and-data-at-rest.feature`,
new), and no route: 968 -> 993 tests, 166 -> 192 cases, 295 -> 320 scenarios,
58 GET routes and 36 write routes unchanged, re-measured on this branch with
the three commands this block already names. `go test ./... -cover` per
package: `internal/auth` 26.2% -> 51.3%, `internal/store` 59.8% -> 57.7% (the
migration's rollback and warning branches are new and untested),
`internal/web` 80.0% -> 80.0%, `cmd/costcrew` 0.0% -> 0.0%.

Invariant 60 (the image holds every binary a deployment runs, from a base
nobody can move, costcrew#75) added 5 tests
(`internal/manifest/image_test.go`), 4 `gates-have-teeth.sh` cases (three
`fail`, one `pass`) and 5 scenarios
(`features/the-image-holds-what-a-deployment-runs.feature`, new), and no
route: 993 -> 998 tests, 192 -> 196 cases, 320 -> 325 scenarios (measured
after invariants 61 to 64 merged), one more feature file, 58 GET routes unchanged, re-measured on this branch with the
three commands this block already names. `components.json` gained
`checked.image` on four components.

Invariant 59 (the HTTP edge: security headers on every response, request
bodies capped, server timeouts) added 18 tests
(`internal/web/hardening_test.go`, 16; `internal/web/httpserver_internal_test.go`,
1; `cmd/costcrew/server_test.go`, 1), 17 `gates-have-teeth.sh` cases (sixteen
`fail`, one `pass`) and 16 scenarios (`features/http-edge.feature`, new), and
no route: 968 -> 986 tests, 166 -> 183 cases, 295 -> 311 scenarios, 58 GET
routes unchanged, re-measured on this branch with the three commands this
block already names. The placeholder number 59 is the coordinator's to
renumber at merge. No gate in `gates-have-teeth.sh` was edited, only
appended to.

Invariant 67 (a cloud provider's own bill reaches the crew as real money,
costcrew#68) added 34 tests (`internal/connectors/cloudfocus_test.go`, 23;
`cloudfocus_pieces_test.go`, 10; `internal/web/cloudfocus_page_test.go`, 1),
22 `gates-have-teeth.sh` cases (twenty-one `fail`, one `pass`) and 13
scenarios (`features/cloud-focus.feature`, new), and no route: 968 -> 1002
tests, 166 -> 188 cases, 295 -> 308 scenarios in 38 files, 58 GET routes
unchanged, re-measured on this branch with the three commands this block
already names. The connector catalogue is still 17 entries, now 10 built and
7 documented (README says so). Numbered 67 as a placeholder the coordinator
renumbers at merge.

Invariants 68 and 69 (a customer unit's spend is in the showback, one row per
unit a person has ruled on, costcrew#74; the crew-cost KPI states the same
signed money found as Results) added 29 tests
(`internal/finops/unitrules_test.go`, 15; `internal/finops/kpi_found_test.go`,
2; `internal/crew/options_unitrule_test.go`, 4;
`internal/deliver/packet_unitrules_test.go`, 3;
`internal/web/unit_showback_test.go`, 5), 16 `gates-have-teeth.sh` cases
(fourteen `fail`, two `pass`) and 11 scenarios
(`features/unit-showback.feature`, new, 10; `features/money-found.feature`,
new, 1), and no route: 968 -> 997 tests, 166 -> 182 cases, 295 -> 306
scenarios, 58 GET routes and 36 write routes unchanged, re-measured on this
branch with the three commands this block already names. Numbered 68 and 69
as placeholders; the coordinator renumbers at merge.

Invariants 72 and 73 (the local engine: where a call goes, and what bounds a
run priced at 0) added 52 tests (`internal/engines/local_test.go`, 8;
`internal/deliver/local_test.go`, 18; `tools/run/local_test.go`, 7;
`tools/run/local_bound_test.go`, 19), 24 `gates-have-teeth.sh` cases (twenty-one
`fail`, three `pass`) and 16 scenarios (`features/local-model.feature`, new),
and no route: 998 -> 1050 tests, 196 -> 220 cases, 325 -> 341 scenarios, 58 GET
routes unchanged, re-measured on this branch with the three commands this
block already names. `components.json` gained the runner's `-model-url`,
`-model-name`, `-local-price-in`, `-local-price-out` and `-max-run-tokens` and
`COSTCREW_MODEL_URL`, `COSTCREW_MODEL_NAME`, `COSTCREW_MODEL_KEY`. The numbers
72 and 73 are placeholders the coordinator renumbers at merge.

Invariants 70 and 71 (what a model is sent is what `-prompt-data` allows; a
pseudonym is stable, private and reversible, and an answer is put back into
real names once) added 72 tests (`internal/deliver`, 50, in
`promptdata_test.go`, `promptdata_gate_test.go`, `promptdata_hostile_test.go`
and `promptdata_golden_test.go`; `tools/run`, 18, in `promptdata_test.go`;
`cmd/costcrew`, 3; `internal/promptfixture`, 1, a package of test support
that is imported by nothing but tests, so the module has 21 packages with
tests where it had 20), 33 `gates-have-teeth.sh` cases (32 `fail`, 1 `pass`)
and 34 scenarios (`features/prompt-data.feature`, new), and no route:
998 -> 1070 tests, 196 -> 229 cases, 325 -> 359 scenarios (measured after
invariants 60 to 64 merged), 58 GET routes and 36 write routes unchanged,
re-measured on this branch with the three commands this block already names. `scripts/features-are-bound.sh` now also
looks for a bound test under `cmd/`, because what the console does at
start-up is only testable by starting it and those tests live beside its
`main`. `components.json` gained the `-prompt-data` flag and
`COSTCREW_PROMPT_DATA` on the console and on the runner. Numbered 70 and 71
because they were claimed that way for this branch; the coordinator renumbers
at merge. No existing test was edited to pass: the prompt gained one line
stating its mode, and every existing test that reads a prompt or a packet
still passes untouched.

Invariant 49 (a cookie is Secure when a TLS proxy in front is what actually
terminates it, section "Read before you change anything" of this branch's
own PR) added 4 tests (`internal/web/behind_tls_test.go`) and one
`gates-have-teeth.sh` case, and no route: 854 -> 858 tests, 96 -> 97 cases,
203 -> 207 scenarios (`features/behind-tls.feature`, new), 58 GET routes and
36 write routes unchanged, re-measured on this branch with the three
commands this block already names; `go test ./...` @measured 2026-09-16,
about 2m9s total (`internal/web` alone: 128.2s).

A Fable 5.1 review of that same PR found five findings (report in the PR
body) and this file's own invariant 49 text was rewritten in place rather
than appended beside, for the same reason PR #51's review of invariant 47
already gives: the property a reader needs is what today's gate actually
measures, not a record of an overclaim ("cannot skip the flag by
construction") that no longer describes it. The fixes added 2 more tests
(`TestLoginOverRealTLSIsSecureWithoutTheFlag`, `internal/web`, finding 3;
`TestBehindTLSLogNamesThePlainHTTPCookieDrop`, `cmd/costcrew`, finding 1)
and 2 more `gates-have-teeth.sh` cases (one per new test, plus
`TestEveryCookieGoesThroughOneSecurePosture` itself hardened in place
rather than duplicated, finding 2), and no route or scenario: 858 -> 860
tests, 97 -> 99 cases, 207 scenarios and 58/36 routes unchanged, all
re-measured on this branch with the three commands this block already
names.

Invariant 50 (every wire type goes out with a severity the envelope
accepts, costcrew#66) added 3 tests
(`internal/stack/severities_test.go`,
`internal/connectors/replace_generated_bus_test.go`,
`internal/web/on_the_bus_test.go`), 3 `gates-have-teeth.sh` cases (two
`fail`, one `pass`) and 3 scenarios in `features/shared-bus.feature`, and no
route: 860 -> 863 tests, 99 -> 102 cases, 207 -> 210 scenarios, 58 GET
routes unchanged, re-measured on this branch with the three commands this
block already names. The same pull request corrects `components.json`'s
sentence about `costcrew-recon` (costcrew#68): it reconciles the generated
ledger and reads no cloud account, and no AWS or GCP billing reader exists
here yet.

Invariant 51 (the charge recorded is the gateway's settlement, costcrew#67)
and the second half of invariant 44 (the tool catalogue in the worst case)
added 15 tests (`internal/deliver/settlement_test.go`, 5;
`internal/deliver/estimate_test.go`, 1; `tools/run/settlement_test.go`, 6;
`tools/run/catalogue_bound_test.go`, 2; `internal/web/planning_ask_test.go`,
1), 6 `gates-have-teeth.sh` cases (five `fail`, one `pass`) and 9 scenarios
(`features/settled-by-the-gateway.feature`, new, 8; one appended to
`features/priced-what-it-reserves.feature`), and no route: 863 -> 878
tests, 102 -> 108 cases, 210 -> 219 scenarios, 58 GET routes unchanged,
re-measured on this branch with the three commands this block already
names.

Invariant 56 (the thresholds are the ones the owner decided, and their
provenance is a closed vocabulary) added 11 tests
(`internal/crew/roles_thresholds_test.go`, 8;
`internal/finops/supervise_tanomaly_value_test.go`, 3), 9
`gates-have-teeth.sh` cases (eight `fail`, one `pass`) and 11 scenarios
(`features/thresholds.feature`, new), and no route: 918 -> 929 tests,
136 -> 145 cases, 244 -> 255 scenarios, 58 GET routes unchanged,
re-measured on this branch with the three commands this block already
names. `scripts/roles-are-bound.sh` gained a fifth property and its summary
line now counts thresholds. One existing test
(`TestNeverFullTextAndThresholdFor`) asserted that T.anomaly's provenance
began `@claude`, which was true of the draft and is the defect's own mirror;
it now asserts the provenance is in the vocabulary. Numbered 56 because
invariants 54 and 55 are the last on `main`; the two pull requests that
follow this one on the same day take 57 and 58.
Invariant 58 (an admin's answer for an owner is never silent) added 23
tests (`internal/web/decisions_behalf_test.go`, 13;
`internal/crew/answer_test.go`, 6; `internal/finops/apply_behalf_test.go`, 4),
10 `gates-have-teeth.sh` cases (nine `fail`, one `pass`) and 23 scenarios
(`features/admin-answers-for-owner.feature`, new), and no route: 918 -> 941
tests, 136 -> 146 cases, 244 -> 267 scenarios, 58 GET routes and 36 write
routes unchanged, re-measured on this branch with the three commands this
block already names. Numbered 58 because invariants 56 and 57 are on the two
pull requests opened before this one on the same day.
Invariant 57 (every analyst family has its class lists; the never list
carries the blocked-task clause, bound) added 16 tests
(`internal/crew/roles_lists_test.go`), 11 `gates-have-teeth.sh` cases (ten
`fail`, one `pass`) and 17 scenarios (`features/job-description-lists.feature`,
new), and no route: 918 -> 934 tests, 136 -> 147 cases, 244 -> 261
scenarios, 58 GET routes unchanged, re-measured on this branch with the
three commands this block already names. `scripts/roles-are-bound.sh` gained
two properties (an analyst family's lists, and the never bindings) and
`roles.yaml` gained the exemption fields and `never_bound`. One existing test
(`TestEveryRoleHasAJobDescription`) asserted that the never list had five
entries, which was the defect's own mirror; it now asserts six. Numbered 57
because invariant 56 (the decided thresholds) is on the pull request opened
before this one on the same day; the pull request after it takes 58.

Invariants 65 and 66 (every gateway call names the person it spends for,
costcrew#73; a task blocked while its call is in flight keeps the block)
added 24 tests (`internal/deliver/onbehalfof_test.go`, 8;
`tools/run/onbehalfof_test.go`, 7; `tools/run/blocked_meanwhile_test.go`, 5;
`tools/bench/gateway_test.go`, 2; `internal/web/planning_ask_owner_test.go`,
2), 20 `gates-have-teeth.sh` cases (seventeen `fail`, three `pass`) and 14
scenarios (`features/the-owner-reaches-the-gateway.feature`, 9;
`features/a-blocked-task-stays-blocked.feature`, 5), and no route: 968 -> 992
tests, 166 -> 186 cases, 295 -> 309 scenarios, 58 GET routes unchanged,
re-measured on this branch with the three commands this block already names.
A number of existing tests gained an owner on the analyst or a run id on the
bus they build, because a gateway call without either is now refused before
it is made; none was weakened. Numbered 65 and 66 here as placeholders the
coordinator renumbers at merge; invariant 57's open limit now points at 66.
Invariant 53 (the supervisor selects among the analysts' own options)
added 10 tests (`internal/finops/supervise_analystclass_test.go`, 8;
`internal/crew/roles_select_internal_test.go`, 2), 8 `gates-have-teeth.sh`
cases (seven `fail`, one `pass`) and 9 scenarios (appended to
`features/options-and-the-decision-request.feature`), and no route:
879 -> 889 tests, 110 -> 118 cases, 219 -> 228 scenarios, 58 GET routes
unchanged, re-measured on this branch with the three commands this block
already names. Two existing tests were rewritten in place because they
asserted the defect (`TestAgreeingOptionsOnTheSameAnomalyAreNotLinked`,
`TestOptionsWithinOneDeliverableNeverContradict`), not counted as new.
Invariants 54 and 55 (a call goes through the gateway that fronts its
engine's wire or is refused; a task the gateway stopped keeps what it
settled, costcrew#82) added 29 tests (`internal/deliver/call_openrouter_gateway_test.go`,
13; `tools/run/gateway_openai_test.go`, 10; `tools/bench/gateway_test.go`, 3;
`internal/web/planning_ask_openai_test.go`, 3; the old
`TestEnginesTheGatewayCannotFrontAreCalledDirectAndSaidSo` was replaced in
place, not counted), 18 `gates-have-teeth.sh` cases (seventeen `fail`, one
`pass`) and 16 scenarios (`features/through-the-gateway.feature`, 11 net;
`features/settled-by-the-gateway.feature`, 5), and no route: 879 -> 908
tests, 110 -> 128 cases, 219 -> 235 scenarios, 58 GET routes unchanged,
re-measured on this branch with the three commands this block already
names. `components.json` gained the `-gateway-openai` flag on the console,
the runner and the bench and `COSTCREW_GATEWAY_OPENAI` on the console and the
runner. Numbered 54 and 55 because the supervisor-selection invariant took 53
on its own branch.

Invariant 48 (this file's own document references) added 2 tests
(`internal/manifest/documents_test.go`) and one `gates-have-teeth.sh` case,
and no route, scenario or write route: 852 -> 854 tests, 95 -> 96 cases,
203 scenarios and 58 GET routes unchanged, all re-measured on this branch
with the three commands this block already names.

Counts follow the suite, measured on `fix/a-driver-carries-the-window-the-option-named`
after branching from `origin/main` past #37's own merge
(test count by `go test ./... -list '.*' | grep -c '^Test'` -- test FUNCTIONS, not
subtests, the convention PR #21, #23 and this file's own `internal/manifest` gate
already use, not `-v | grep -c '^--- PASS'`, which over-counts anything using
`t.Run`; packages by `go list -f '{{if or .TestGoFiles .XTestGoFiles}}...'`;
`grep -c '^run_case ' scripts/gates-have-teeth.sh` -- the trailing space matters:
without it the pattern also matches the function's own `run_case() {`, one line
above every real invocation, and over-counts by one, which is what the "68" this
block carried before B6b already was (found while reconciling counts for this
step; the script's own summary line, "N passed, N failed", is the count that was
actually true both before and after); `grep -rc Scenario: features/*.feature`;
2026-09-03); nothing here keeps them current automatically, so they lag whichever
branch last updated them by hand (B1a's own merge left this block at 282/48/59
while its own PR body reported 301/52/70). Invariants 1, 2 and 5's own route
counts (48/30/30 -> 50/34/34 for B5, then 50/35/35 for C9's one new write route,
`/desk/{name}/lift`) were re-measured while touching this file each time, since
the routes each PR added are directly what moved them. B6b (this file's own
invariant 32) moved 515 -> 528 tests (internal/deliver gained 8, 3 of them
moved from tools/run rather than new; tools/run's own count fell by 2, net of
one new structural test; tools/bench gained 7, 5 in the first pass and 2 more
in coordinator review's -stack-host fix) and 67 -> 69 gates-have-teeth.sh
cases (the second-door mutant, one case per binary). Feature scenarios
105 -> 115 (8 in the first pass, 2 in the -stack-host fix). B4 step two
(this file's own invariant 33) moved 528 -> 567 tests (internal/crew
gained 22 across two new files, `plan_ask_test.go` and
`plan_ledger_test.go`; internal/deliver gained 8, `plan_packet_test.go`;
internal/web gained 8, `planning_ask_test.go`; tools/run gained 1, the
planner-isolation check) and 69 -> 73 gates-have-teeth.sh cases (the four
named mutants). Feature scenarios 115 -> 126 (11 new). Write routes
(invariants 2 and 5) moved 34 -> 36 with the two new POST routes;
invariant 1's GET count (50) is unchanged, since neither new route is one.
This file's own invariant 34 (DRIVER-WINDOW-SPEC.md) moved 567 -> 590 tests
(internal/crew gained 10, `options_driverwindow_test.go` (8 in the first
pass, 2 closing coverage gaps found while reconciling this step: the save-
time gate's own byte cap, and `EnsureOptionTarget`'s migration); internal/finops
gained 7, `apply_driverwindow_test.go` (5 in the first pass, 2 for a
bypassed target that fails to decode), plus `TestApplyDriverRecurringWritesADriversRow`
in `apply_test.go` rewritten in place rather than counted as new;
internal/deliver gained 3, `prompt_test.go`; internal/web gained 3, appended
to the existing `options_test.go` (2 in the first pass, 1 for a bypassed,
malformed target)) and 73 -> 74 gates-have-teeth.sh cases
(the one named mutant this invariant's own gate case plants; the other
three it names were planted by hand and reverted rather than kept
permanent, the same shape invariant 27's own history already describes).
Feature scenarios 126 -> 129 (the three scenarios in
`features/driver-window.feature`). No route moved: the task page's own
`/task/{id}` route is unchanged, and the new Window row is conditional
markup inside it, so invariants 1, 2 and 5's own counts are untouched.
This file's own invariant 35 (PRICE-DISPLAY-SPEC.md) moved 590 -> 598 tests
(`tools/run` gained 6, a new file `reserved_worst_case_test.go`, plus 1 in
`due_test.go`; `internal/deliver` gained 2, `estimate_test.go`) and
74 -> 75 gates-have-teeth.sh cases (the one named mutant this invariant's
own gate case plants; the other two its own report names -- a hardcoded
multiplier, and the multiplier on one figure but not the other -- were
planted by hand and reverted rather than kept permanent, the same shape
invariant 27's own history already describes). Feature scenarios 129 -> 134
(the five scenarios in `features/priced-what-it-reserves.feature`). No
route moved: this fix touches `tools/run`, `tools/bench` and
`internal/deliver`'s own arithmetic, and the one `internal/web` file it
touches (`cadence.go`) changes what number an existing route's existing
template prints, not the route table itself, so invariants 1, 2 and 5's own
counts are untouched.
Invariant 36 (PARTNER-BUDGETS-RIGHT-SPEC.md), rebased twice while open:
past invariant 34 above (#41) and #40's `caught` -> `fail` rename (no case
count change, 20 renames), then past invariant 35 above (#42, which landed
under the SAME number 35 this PR had first claimed after the first rebase,
hence 36 now): moved 598 -> 602 tests (internal/crew gained 3,
`reads_rights_test.go` plus one in `mandate_test.go`; tools/run gained 1,
the dispatch-level reproduction) and 75 -> 77 gates-have-teeth.sh cases
(the two named mutants, one per direction). Feature scenarios 134 -> 136
(2 new). This PR touches no route and adds none; every invariant's own
route count is unchanged.
Invariant 46 (PARTNER-BUDGET-RECOMMENDATIONS-SPEC.md), rebased twice while
open: first past invariants 34-36 above as they stood then (#41, #42,
#43), then past the Phase C integration (#44), which renumbered those
three to 43-45 and added nine of its own (34-42) ahead of them, so this
invariant's own number moved 34 -> 37 -> 46 across the two rebases. Final
count, measured against what actually lands beside it: 827 -> 844 tests
(internal/connectors gained 8, `budgetrecommendations_test.go`;
internal/deliver gained 9, `partnerbudget_test.go`) and 93 -> 94
gates-have-teeth.sh cases (the guardrail mutant, the only one of the
spec's three kept as a permanent case). Feature scenarios 189 -> 195 (6
new, `features/partner-budget-recommendations.feature`). The connector
catalogue (package comment, invariant 22) moved from 11 entries (1 built,
10 documented) before this branch started, to 14 (5 built, 9 documented)
once Phase C's own rightsizing readers and `saas-seats` reader landed, to
17 (8 built, 9 documented) with this step's three new readers; README.md's
own "Ten connectors... Seven built" sentence was already stale before this
branch started (measured against `origin/main` before branching: 11/1/10,
not 10/7/3) and Phase C's own merge left it further stale still ("Eleven
connectors... Two built", omitting that its own three rightsizing readers
and the `saas-seats` reader were also newly Built); corrected here to the
true count (17/8/9) alongside all six of the newly-built connectors' own
names, rather than left wrong a third time by an edit that touches the
same sentence and does not fix it. No route moved: this feature adds no
`internal/web` file and changes none.

C5 re-measured the same way, with the SAME grep bug this file carried until
today: 515/68/105 was stated at the time as `main`'s own numbers at #28's
merge, but the true `run_case` count there (corrected grep) is 67, not 68 --
515/67/105 is what the three commands, run correctly, actually give at
602fa25. Only invariant 1's own route count had drifted for an unrelated
reason, 50 stated against 56 actual GET routes in `server.go` at that same
commit, unnoticed since B5 because nothing that landed between the two
touched a route AND this file in the same PR. 515/67/105 -> 532/68/114 is
C5's own original delta (17 tests: 9 in `internal/connectors`, 5 in
`internal/deliver`, 3 in `internal/web`; one `run_case`, C5-SPEC.md's own
named mutant; nine scenarios, `features/rightsizing.feature`); 56 -> 57 is
the one route this branch adds.

Re-measured again 2026-09-03 after coordinator review of PR #34: two more
tests (10 in `internal/connectors`, 4 in `internal/web`, both up by one),
without adding a route, a scenario or a `run_case` (the existing
"rightsizing: rank by current cost" case is retargeted at its new location
instead of a second one being added -- invariant 38's own gate list says
where). 532/68/114 -> 534/68/114, and the harness itself, run on the
resulting clean committed tree, printed `teeth: 68 passed, 0 failed` --
the one number in this whole block that is `@measured` rather than
`@claude`'s arithmetic on top of a grep.

Invariant 47 (C8-LEADERSHIP-SPEC.md): this branch forked from `origin/main`
before costcrew#45's own invariant landed; once fetched, it had taken 46, so
this one is 47 rather than colliding with it, the exact contingency the spec
itself named before either PR existed. Moved 844 -> 851 tests (`internal/web`
gained 7, `leadership_test.go`) and 94 -> 95 gates-have-teeth.sh cases (one
permanent case, retargeted in coordinator review -- see the paragraph below
-- plus two more the spec names, planted by hand and reverted rather than
kept as permanent cases: a draft leadership pack listed alongside the
published ones, and a publish control rendered inside the per-pack loop,
the same shape invariant 27's own history already describes). Feature scenarios 195 -> 202 (the seven
scenarios in `features/leadership.feature`). GET routes 57 -> 58 (the one
route this branch adds, `/leadership`); no write route anywhere in it, so
invariants 2 and 5's own route counts are unchanged.

Re-measured again 2026-09-03 after coordinator review of PR #51: the review
found the defect invariant 47's own paragraph above now describes --
`printf "%.1f" .Numeric` collapsing a real cost-per-outcome reading to
"0.0" -- so `Value`/`PrevValue` replace `Numeric`/`PrevNumeric` in the
template and the paragraph above was rewritten in place to match rather
than left describing code that no longer exists (the one exception to this
file's usual "append, do not rewrite" convention: the property a reader
needs here is what the CODE does today, not a record of what it used to
do, since the wrong version is not merely superseded but actively
misleading about how invariant 47's own guard now works). 851 -> 852 tests
(`internal/web` gained 1,
`TestTheLeadershipPageShowsASmallCostPerOutcomeWithoutLosingItsDigits`);
95 gates-have-teeth.sh cases, unchanged in COUNT -- the one permanent case
was retargeted at the new fault in place rather than a second one being
added, the same shape invariant 38's own "rank by current cost" retarget
already describes. Feature scenarios 202 -> 203 (one new, in the same
file). No route moved.

The gates in this repo are Go tests rather than shell scripts, so
`gates-have-teeth.sh` mutates the PRODUCT and requires the test to go red.
Read its header before adding a case: two of its properties exist because Go
makes a silent pass easy, and one because a mutation that does not compile
fails `go test` with the same exit code as a caught fault.

## Hard invariants

Each one carries how it is held today. `(gate: ...)`, `(test: ...)`,
`(partly gated: ...)` or `(not enforced)`, and use the weakest one that is
true. An invariant with no check, written as though it had one, is worse than
an absent invariant.

1. **No route answers a stranger.** Every route turns an unauthenticated
   caller away, with nine exceptions listed in `publicRoutes`, each carrying
   its reason in the source. They are not one kind of thing: `/login`,
   `/logout`, `/healthz` and `/static/` genuinely answer anybody;
   `/login/oidc` and `/login/oidc/callback` are the way in through an identity
   provider (invariant 74) and answer 404 when none is configured; `/signup` is
   open only while nobody can administer the installation (invariant 10); and
   `/calendar` and `/stats` are aliases that redirect to a guarded page.
   *(gate: `TestEveryRouteRequiresASession`, which walks all 62 GET routes
   registered in `server.go`. Its regexp is anchored to the registration and
   not to the string `HandleFunc`, because it once fired on a route named in a
   COMMENT, and a gate that fires on prose gets deleted the first week.)*

2. **A viewer may read and export, and may write nothing.**
   *(gate: `TestAViewerCannotWrite`, all 36 write routes against a real viewer
   session with a real CSRF token. It requires THE role refusal by its wording,
   not any refusal: accepting any message made it pass on 26 of 27 routes whose
   handlers happened to complain about something else first.)*

3. **Managing accounts is an admin's job, and it is a higher bar than acting.**
   An operator may spend the budget and may not hand anybody else the ability
   to.
   *(gate: `TestAnOperatorCannotEscalateThroughAccounts`, which checks the
   DATABASE rather than the redirect, because a handler that writes and then
   complains would pass a redirect check.)*

4. **Only the agent's owner, or an admin, manages an agent.** Remove,
   transfer, re-brief and state, plus the re-brief page itself. An admin is
   included because somebody has to clean up after a person who has left, and
   that is exactly when the owner cannot act.
   *(gate: nine tests in `internal/web/ownership_test.go`. One of them,
   `TestTheOwnerAndAnAdminCanStillManage`, exists because every other test here
   proves somebody is REFUSED and a fix that refused everybody would pass all
   of them.)*

5. **Every write route refuses a request without a valid CSRF token.** The
   check is in five places, not one: `s.checked` and four handlers with their
   own copy.
   *(gate: `TestEveryWriteRouteChecksCSRF`, 36 routes with an empty token and
   with a wrong one, requiring the CSRF wording specifically. Until
   2026-08-23 this was one route of thirty-three.)*

6. **Spend is attributed by the owner recorded ON the charge**, never by who
   owns the agent today. Otherwise an agent changing hands rewrites history for
   two people: the new owner's total jumps by an amount they never authorised
   and the previous owner's drops by the same.
   *(gate: `TestSpendByOwnerReadsTheChargeNotTheRoster` and
   `TestATransferSplitsTheSpendAtTheHandover`. A transfer moves the charges on
   OPEN work and leaves closed work with whoever authorised it; moving
   everything would mean there is no history at all.)*

7. **The same estate renders the same way every time.** Nondeterminism here
   does not look like a bug, it looks like a table whose rows moved, which a
   reader takes for new data.
   *(gate: `TestAIUnitsAreOrderedTheSameEveryCall` and
   `TestPagesRenderTheSameTwice`. The second scales its repeat count to the row
   count, because comparing two renders of a four-row table is close to a coin
   toss: ranging a Go map is a rotation from a random start, not a uniform
   shuffle, and three repeats caught a real fault only 17 times in 20.)*

8. **A right this console can grant has an explanation, and an explanation
   has a right.** Both directions, because the second rots quietly.
   *(gate: `TestEveryGrantableRightIsExplained`,
   `TestNoExplanationOutlivesItsRight`, `TestNoSkillGrantsARetiredRight`. The
   third guards the way a retired right comes back, which is not the roster but
   `RightsFor` deriving rights from skills on the next hire.)*

9. **An attestation is never invented.** A method with no evidence is a word:
   it can be neither checked nor disproved, and an identity graph that believes
   it stops asking about an agent bound to nothing. This console once derived
   attestations for 12 of 39 agents from their permission lists, which was
   worse than `none`, because idryx then stopped flagging them.
   *(gate: `ValidAttestation` plus `TestAnAttestationHasToCarryItsEvidence`,
   `TestHiringRefusesAnAttestationWithNoEvidence`,
   `TestSeedingClaimsNoAttestation`.)*

10. **Registration is open while nobody can administer this installation**,
    not while the users table is empty. The estate seeds five owner accounts
    with unusable passwords, and counting ACCOUNTS made a brand-new
    installation refuse the first person who opened it.
    *(gate: `TestSignupIsOpenUntilThereIsAnAdmin`.)*

11. **Starting the console twice changes nothing the second time.** Every
    startup step is a migration or a backfill and every one runs on every
    start.
    *(gate: `TestBackfillMandateConverges`, `TestSeedOwnersIsIdempotent`,
    `TestSeedOwnersDoesNotUndoAPlacementAPersonMade`,
    `TestEnsureOwnershipHistoryIsSafeToRunAgain`. The first exists because
    every start reported filling in a mandate for two analysts and never had:
    SQLite counts the rows an UPDATE MATCHED, not the rows whose values
    differ.)*

12. **The journal is a chain, and the audit page says where it broke rather
    than that it is broken.**
    *(gate: `TestAnEditedEntryStillBreaksTheChain`,
    `TestAWholeNumberInAnEntryDoesNotBreakTheChain`,
    `TestTheAuditPageVerifiesTheChain`. The second is there because JSON
    round-tripping turns an int64 into a float64 and the writer and the
    verifier then disagree about the same bytes.)*

13. **Figures reconcile across pages.** One number cut two ways must give one
    answer. Four separate disagreements have been found this way, and each
    looked entirely plausible from one side.
    *(partly gated: `TestOwnersAndCrewAgreeOnUnboundAgents` and the
    reconciliation tests in `internal/world`. There is no gate that walks every
    pair of pages showing the same figure, and there could not easily be one:
    the pairs are known to people and not to the code.)*

14. **Every scenario in `features/` names a test, and every name is real.**
    The scenarios come from the owner's own asks, recorded above each one
    under `@decided` with the date and a paraphrase, never his own words
    (this repository is public; invariant 83), and are not derived from the
    code: a scenario written by reading what was built only proves it can be
    described.
    *(gate: `scripts/features-are-bound.sh`, reachable from the suite as
    `TestFeatureBindingsHold`. It checks the POINTER in both directions and
    deliberately not whether the test asserts what the scenario says, which
    nothing mechanical can. There is no BDD runner: three runners with three
    step-definition styles across the estate would cost more surface than the
    readability they buy, and that is my call rather than his.)*

15. **Every gate can go red.** A new gate is not finished until
    `scripts/gates-have-teeth.sh` has a case that plants its fault.
    *(gate: `scripts/gates-have-teeth.sh` itself, checked by hand on
    2026-08-23: gutting an assertion reports TOOTHLESS, a dirty tree is
    refused, an already-red gate is UNJUDGEABLE rather than judged, and a kill
    restores the tree. @measured 2026-09-03: an expect word `run_case` does
    not define is refused as UNKNOWN EXPECT rather than counted a pass, found
    because twenty cases had silently carried `caught` instead of `fail` and
    printed `ok` whatever their mutation did.)*

16. **A deliverable says whether a person's money bought it.** The estate
    ships 279 generated drafts; a live run adds real ones to the same table,
    with the same author, the same state and the same shape. After the first
    full run 63 real ones sat among 342 and nothing could tell them apart.
    `docs/live-agents.md` named this before the runner existed and the runner
    was built without it anyway.
    *(gate: `TestARunnerDeliverableIsMarkedLive` and
    `TestTheTaskPageShowsWhichDeliverableWasWrittenLive`, one for the writer and
    one for the reader, because a marker no page displays is not a marker. The
    column defaults to `fixture`, which is the safe direction: a row whose
    provenance is unknown must not read as evidence of a real call. The SPEND is
    named too, since 2026-08-24, on all three pages that show a mixed cost:
    `TestTheCrewPageSaysWhatOfItsFigureIsReal`,
    `TestTheCrewCostKPISaysWhatIsRealMoney`,
    `TestTheAgentCardSaysWhatOfItsCostIsReal`. One function, `crew.RealMoney`,
    writes the sentence for all three, because three copies of one fact is how
    two pages come to disagree about it. The card reads `LiveSpendBy`, per
    analyst, and its test gives a second agent 0.99 of live spend and requires
    that it not appear on the first agent's card.
    `TestTheKPISaysNothingAboutMoneyNobodySpent` holds the other direction: a
    console where no agent has run says nothing about real money.)*

17. **A run cannot walk past its ceiling by running things at once.** Each call
    reserves its worst case BEFORE it starts and settles the difference after,
    so four calls in flight cannot each pass a check against the same unspent
    balance.
    *(gate: `TestTheCeilingHoldsUnderConcurrency`, `TestAFailedCallReturnsItsReservation`.
    The first passed against a budget that ignored reservations entirely until
    it was rewritten to HOLD its reservations open: it settled each call
    immediately, so no two ever overlapped, and the one fault it existed to
    catch could not reach it.)*

18. **What the console says a run cost is what the run cost.** Cents cannot
    hold a fifth of a cent and a model call costs about that, so the rounding
    happens once, over the whole run, and the cents are handed out by largest
    remainder. Rounding per CALL recorded 0.56 for a run that billed 0.2337;
    rounding per TASK recorded the same, because the runner makes one call per
    task.
    *(gate: `TestTheLedgerDoesNotOverstateManySmallCalls`, with both faults in
    `gates-have-teeth.sh`, and `TestSettlingTheSameRunTwiceChangesNothing`
    because settling runs on every run. The test that let the second fault
    through put all 44 calls on ONE task, where per-task rounding happens to be
    right: a test can only prove what it describes.
    @measured 2026-08-24, a full run: router 0.2342, board 0.24, crew page
    3871.35 -> 3871.59.)*

    costcrew#67 (2026-09-18): "what the run cost" is the gateway's own
    settlement of each call when there is one, not this repository's
    arithmetic on the provider's token counts; invariant 51 holds that. The
    rounding rule here is unchanged and now rounds the settlement: it lands
    in `tasks.live_micros` in micros and `SettleLiveSpend` rounds the run
    once, up, exactly as before.

19. **Nothing may move the sidebar under the cursor.** Three attempts, and the
    middle one made it worse, so all three are written down in the CSS itself.
    Sticky gave the panel its own scrollbar, invisible and reset by every page
    load. Static put it in the flow, where a trackpad's momentum slid the whole
    list after the finger had left it: the owner clicked Accounts four times and got
    Desks, Crew and Budgets, 574px, 682px and 466px away. Fixed is the only one
    the page cannot touch.
    *(gate: `TestThePageCannotMoveTheSidebar` and `TestTheSidebarFitsAWindow`,
    which are budgets on the CSS because Go cannot lay out a page. @measured,
    Chrome at 1440x1020 with the page forced to 3000px and both nav.scrollTop
    and main.scrollTop forced to 400: nothing moved it, all 26 links visible,
    zero mismatches; 92 page-and-size combinations clean afterwards. Below
    936px of viewport the panel keeps an internal scroll, which is what any
    list too long for its box does; the structural answer is fewer
    destinations and that is the owner's call. It was made in the other
    direction on 2026-09-03, for the one page nothing led to:
    `@decided 2026-09-03`, Rightsizing goes on the sidebar, because reading
    the site's own screenshot of it, the owner looked for a Rightsizing tab
    in the side menu and could not find one. Rightsizing is the
    28th link, and the budget moved with it rather than the link going in
    under a stale number. @measured 2026-09-03, the in-app browser against a
    real console on a fresh store, five viewport heights, reading
    `nav.scrollHeight` against `nav.clientHeight` and the last link's own
    bottom edge: content 980px, slack 40px at a 1020px viewport and 20px at
    1000px, no scrollbar of its own at either; the scrollbar returns at 990px
    and below. One link costs 28px, so the height at which the trap returns
    moved from about 964px to about 992px, and the band this change costs is
    a viewport between those two figures. Anybody shorter than that was
    already scrolling before it.)*

20. **A figure that mixes generated and real money says so.** Both themes are
    measured, not eyeballed: the marker's first border was 1.2:1 against its
    surface in light mode, which is the console's container vocabulary, not its
    state vocabulary.
    *(gate: `TestTheCrewPageSaysWhatOfItsFigureIsReal`,
    `TestTheLiveMarkerIsDrawnLikeAMarker`. @measured 2026-08-24: marker text
    6.53:1 light and 7.17:1 dark, border 4.8:1 and 5.2:1; the ten text pairs on
    the overview pass in both themes, thinnest slack 0.29 on the state chip.)*

21. **A skill on the roster is a skill this console can back with rights, and
    the hire form offers exactly that set.** `rightsForSkill` is the source of
    truth for what a skill grants; `SkillPool`, what the hire form offers, is
    its sorted keys, derived rather than written by hand a second time. Before
    this, `SkillPool` was a hand-kept list of fifteen while `rightsForSkill`
    already defined thirty-eight, so thirty of the roster's forty-five skill
    strings were never offered by the form, and nine of them (including
    `sql-readonly`, a RIGHT written where a skill goes, on the three
    investigators) had no rights entry at all: an analyst holding one was
    seeded with the figures-read floor and nothing its own mission needed.
    *(gate: `TestEverySkillOnTheRosterHasRights`,
    `TestSkillPoolIsExactlyTheSkillsWithRights`. The sustainability analyst's
    two skills were renamed onto the map's existing `carbon-accounting` and
    `sustainability-reporting` rather than adding new entries under the
    roster's old names; `RenameRetiredSkills` carries an installation seeded
    under the old names onto the new ones, once, topping up only the rights
    the new name adds.)*

22. **A connector is Built only if a reader is registered for it.** The
    package comment has said Built means "there is a reader and a test" since
    the catalogue was written; the field itself was set by hand on every
    entry regardless, and seven of ten said Built while no reader existed
    anywhere in the module for any of them. `Status` is now derived from the
    `readers` registry in exactly one place (`deriveStatus`, run from
    `init()`), so an entry can never again claim more than the registry
    backs. The registry is empty today: every entry is honestly `Documented`,
    and each of the seven that used to say otherwise now says so in its own
    Note.
    *(gate: `TestBuiltMeansAReaderExists`. `Import` still refuses a metered
    connector without confirmation FIRST, before it ever asks whether a
    reader exists: `TestImportRefusesAMeteredConnectorWithoutConfirmation`.
    Once past that gate it looks up the reader and, finding none, returns the
    same refusal it always has: `TestImportRefusesADocumentedConnector`.
    `TestCountsMatchTheCatalogue` and `TestImportCallsARegisteredReader`
    round out the four.)*

23. **A role decides what its job description lists, and nothing else.** The
    card, the prompt packet and the mission seeded onto every analyst are
    three renderings of one file, `internal/crew/roles.yaml`, not three
    hand-written copies of the same thirty-nine sentences. Before this,
    `missionFor`'s switch statement said what an analyst was FOR and nothing
    else read it, so a prompt could tell an analyst nothing about what it
    might decide alone or where a purchase, an infrastructure change or a
    vendor negotiation had to go instead. Three classes are owned by nobody
    in the crew for exactly that reason: `purchase`, `infra.change` and
    `vendor.negotiate` are never a decision the console applies, only ever an
    option a person acts on outside it.
    *(gate: `scripts/roles-are-bound.sh`, reachable from the suite as
    `TestRolesAreBound`, holding four properties both ways: every class named
    in code exists in the file and every class in the file is owned by
    exactly one link; every roster name matches exactly one role family and
    every family matches at least one roster name; every class a role
    decides alone is within what its rights back; and the supervisor's
    `hands_to_owner` is exactly the set of classes the owner owns, plus the
    two named conditions. `crew.MayDecide` and `crew.Escalates` are the two
    functions everything above reduces to, tested directly by
    `TestARoleCannotDecideAClassItDoesNotOwn`; `TestEveryRoleHasAJobDescription`
    and `TestThePromptCarriesTheJobDescription` hold the card and the prompt
    packet. `Post`, `Return` and `Approve` each ask `MayDecide` for the
    actor's link before touching the database, refusing with
    `ErrMayNotDecide` otherwise; every caller today passes "owner", so the
    refusal never fires in production, and
    `TestPostReturnApproveRefuseALinkThatMayNotDecide` is what proves the
    check is real code on that path rather than a promise standing next to
    it.)*

24. **A generated estate is never mixed with real money.** The first reader
    the registry has ever held (`tokenfuse-focus`) refuses every row while
    `charges` still holds generated ones (`provenance IS NULL`), unless the
    operator passes `-replace-generated`. With it, the generated `charges`
    (scoped to `provenance IS NULL`, so a later connector's own real rows are
    never touched by an earlier one's flag), `drivers`, `attribution` and the
    seeded `anomalies`, `tasks`, `artifacts`, `sprints`, `forecasts` and
    `chargeback` rows are removed FIRST, in one transaction, and the removal
    is journaled; the roster, accounts and connections are not on that list.
    Emptying the seeded board this way is what found a second bug: `KPIs()`'s
    first-pass-acceptance query summed `tasks` with two of its three `SUM`s
    missing the `COALESCE` the query beside it already carried, so an operator
    who used the flag and then opened `/kpis` got a 500 rather than a page
    that had never seen a task.
    *(gate: `TestGeneratedEstateIsNotMixed`, both directions: the refusal
    (nothing written, the generated rows untouched, no journal line) and the
    flag (the generated rows gone, the real ones present, a
    `generated_estate_replaced` entry in the chain). The `COALESCE` fix is
    held by every test in `internal/finops/ai_test.go` that runs `KPIs()`
    against a store carrying real rows and nothing generated.)*

25. **A per-call amount is never rounded before it is summed.** `ai_calls`
    keeps each call's own cost in `money.Micros` (millionths of a unit), not
    cents: an LLM call is routinely worth a few tenths of a cent, and a
    column that rounds every one to the nearest cent on its own loses all of
    them before they have a chance to add up. Ten calls at $0.0035 are three
    and a half cents, not zero. `deriveCharges` sums a whole day's Micros in
    SQL, exact 64-bit integer arithmetic, and rounds to Cents exactly once,
    half away from zero, the same convention `money.Parse` and `money.Bps`
    already use. The first version of this reader parsed `BilledCost`
    straight into `money.Cents` and rounded every row on its own before it
    was ever summed; a review before merge, not a test that had been
    written yet, is what caught it.
    *(gate: `TestSubCentCallsRoundHalfAwayFromZeroOnceSummed` (two calls
    round up to one cent; ten calls sum to an exact tie at 3.5 cents and
    round up to four, not down to three) and
    `TestCostIsNeverParsedThroughFloat64` ($0.000249 comes back as exactly
    249 micros through `money.ParseMicros`; a float64 round-trip of the same
    string gives 248). `internal/money`'s own `TestSubCentCallsRoundHalfAwayFromZeroOnceSummed`
    and `TestMicrosCentsIsSymmetric` hold the arithmetic in isolation.)*
26. **A tool is called only under a right the analyst holds, and a query
    reaches only the charges.** Before this, a skill on the roster was a tag
    on a card and the model calling anything on the analyst's behalf did not
    exist. `dispatch()` (`tools/run/dispatch.go`) looks a call up by name,
    refuses one this console never registered, and refuses one
    `crew.RightsFor(analyst.Skills, analyst.State)` does not cover -- named to
    the model, journaled to the shared bus as a `tool_call` event, printed to
    the console -- before the tool's own function is ever reached.
    `charges_query`, the one tool whose argument the model writes as SQL
    rather than picks from a schema, is checked independently of the right
    gate, in two layers that do not trust each other: `tablesInSQL` walks the
    statement's own FROM/JOIN structure as a first, cheap pass, and
    `refuseUnknownTables` -- added after review of PR #20 found that the
    first pass alone was not enough to trust on its own -- tokenizes EVERY
    identifier the statement contains, in every quoting form SQLite accepts
    (bare, `"double"`, `` `backtick` ``, `[bracket]`), and refuses the
    statement if any one of them is the name of a real table or view this
    database currently has (`sqlite_master`, read fresh on every call, so a
    table added next month needs no code change) that is not `charges`,
    `drivers` or `attribution`. WITH (a CTE is a derived table by another
    name and this tool's three allowed tables need none), `sqlite_*`,
    `pragma_*` and a `main.`/`temp.` schema qualification are refused
    outright, unconditionally, wherever they appear in the statement, with
    no database round trip needed to know it. The text must be one `SELECT`;
    every write keyword, `;`, `--` and `/*` are refused outright. The
    statement runs on a SECOND connection SQLite itself keeps in
    `query_only` mode on every physical connection it opens
    (`internal/store.OpenReadOnly`, not a single `PRAGMA` run once against
    whichever connection a pool happened to hand back), a 5-second deadline,
    and the result is capped at 200 rows regardless of what the statement
    itself asked for.
    *(gate: `TestAToolTheAnalystHasNoRightForIsRefused`,
    `TestAnUnknownToolIsRefused`, `TestMissingRequiredArgumentIsRefused` for
    the dispatcher; `TestChargesQueryHostileInputs` (every hostile input
    B2-SPEC.md section 3.3 names, plus PR #20 review's own list -- a derived
    table followed by a comma-continued disallowed table, every quoting
    form, `main.`, `pragma_table_info(...)`, `sqlite_schema`, a CTE, all as
    subtests, each required to name its own reason) and
    `TestChargesQueryHostileInputsNeverTouchARow` (the same inputs run
    through the full tool against a store with a canary row in `analysts`,
    requiring the row unchanged and its marker absent from every result) for
    `charges_query`; `TestOpenReadOnlyRefusesAWrite` for the read-only
    connection on its own; `TestWrapWithLimitCapsTheStatement` and
    `TestRefuseUnknownTablesCatchesARealDisallowedTable` each isolate one
    layer directly, calling it rather than the full pipeline, because an
    end-to-end test alone cannot tell "this layer works" from "a different,
    redundant layer already caught it" -- which is exactly what happened
    once already (`wrapWithLimit`'s own mutant passed
    `TestChargesQueryResultIsCappedAt200Rows` outright the first time it was
    tried) and would have happened again here: `tablesInSQL` turned out to
    already catch every hostile input this file constructs, including the
    ones PR #20's review named as the reason to add `refuseUnknownTables` at
    all -- read `tablesInSQL`'s own comment for what its predecessor claimed
    about a comma-list continuing past a derived table, tested and found
    false. `TestATableNamedCTEPassesTablesInSQLButNotTheWithBan` is the one
    case that does isolate a real gap: a CTE named `charges` shadows the
    real table, `tablesInSQL` sees only the allowed name and finds nothing
    to refuse, and only the whole-statement WITH check stops a model reading
    fabricated numbers under the real table's name.
    `scripts/gates-have-teeth.sh` plants and catches six mutants: dropping
    the table allow-list, dropping `_query_only` from the read-only
    connection's DSN, dropping the semicolon refusal, dropping the row cap,
    dropping `refuseUnknownTables`'s own check, and dropping the
    whole-statement WITH check.)*

27. **An analyst's deliverable ends in options, never an action; a stamp is
    what applies one, and options in the SAME deliverable are alternatives,
    never independent actions.** `@decided 2026-09-02`: an analyst offers a
    choice of the decisions it considers right, first to the supervisor (the
    lead agent), and the supervisor in turn asks the user who owns these
    agents what to do next. A fenced `options`
    block at the end of the body (`crew.ParseOptions`) names one to three
    classes from the SAME closed vocabulary `jobDescriptionBlock` already
    shows the model (`crew.ValidClassesFor`, the writing role's own
    `decides_alone` and `hands_up`); a class outside it is refused WHOLE at
    save time -- `crew.ValidateAndSaveOptions`, called from `saveDraft` --
    the deliverable keeps its prose and loses its options, the task is
    returned (`crew.Return` with `actorLink` `"supervisor"`, the class it
    decides alone), and `option_refused` is journaled with the reason, from
    inside that function so a caller cannot forget to. Naming NO options is
    refused the same way unless `crew.AllowsNoOptions` allows it, true only
    when the writing role's WHOLE vocabulary -- `ValidClassesFor`,
    `decides_alone` and `hands_up` together -- is empty or entirely prose
    (`commentary.variance`, `commentary.showback`, `forecast.project`);
    checking `decides_alone` alone let a role with a real `hands_up` list (a
    reporter's `explainer.publish`, `message.team`) skip the block on
    nothing.

    `internal/finops.Apply` is the one table (B3-SPEC.md section 3) that
    turns an option into a side effect, reusing the plane that already owns
    it (`anomaly.Explain/Dismiss/Accept`, `finops.Freeze/Close/Reopen`,
    `estate.InsertDriver`, extracted from `Seed`'s own inline insert so a
    second caller does not copy the column order by hand); three classes
    (`allocation.rule`, `budget.set`, `explainer.publish`) were recorded only
    at the time this invariant was written, because the generic option shape
    carried no rule id, team, month or explainer id for them to act on, and
    inventing one would be exactly `commit money`'s neighbour on the
    never-list, "invent a number it was not given" -- see the PR body.
    `allocation.rule` gained the companion field this paragraph describes the
    lack of (invariant 35, C2-SPEC.md); `budget.set` and `explainer.publish`
    still have none and are recorded only exactly as this paragraph
    originally found them. Applying one option marks every OTHER
    live option of the SAME deliverable, and every live rival option of a
    DIFFERENT deliverable answering the same `anomaly.explain` question (next
    paragraph), `not_chosen` (`crew.LiveRivalsOf`, called from inside `Apply`
    so every caller -- the supervisor's own auto-apply, the owner's web
    route -- gets this for free, with no special-casing); `not_chosen` is
    free text, no schema change, and is the only state a rival option of an
    applied one ever reaches -- there is no `dropped` state anywhere in this
    file.

    `internal/finops.Supervise` is the supervisor's pass (`-supervise` on
    the runner, needs `-sprint`; a console button on the sprint page):
    collect the sprint's posted deliverables' open options, group them by
    their OWN deliverable (a group is decided together, never as independent
    rows), rank by saving then risk, and for each deliverable's top-ranked
    option apply it as the supervisor's own act when BOTH
    `crew.SupervisorMaySelect(class)` allows it (its own classes, and the
    analysts' classes through `option.select`; invariant 53) AND its `figure_cents` is at
    or under `roles.yaml`'s own `T.anomaly` threshold
    (`crew.ThresholdFor("T.anomaly")`, read from the roles data, never a
    literal and never the writing analyst's own guard headroom -- comparing
    a cloud figure against an LLM-spend guard compares units that do not
    compare); otherwise the WHOLE deliverable's options are carried into ONE
    decision request per owner per sprint (`crew.WriteDecisionRequest`
    rewrites the existing artifact rather than duplicating it), posted
    automatically once every carried option for that owner is answered.
    Nothing is ever dropped: a figure over `T.anomaly` is a key decision
    carried to the owner even for a class the supervisor's own job
    description would otherwise decide alone, and a contradiction -- two
    DIFFERENT deliverables' `anomaly.explain` options naming a different
    cause for the SAME anomaly, with different summaries -- is exactly
    `roles.yaml`'s own `hands_to_owner_conditions`, "any question two
    analysts answer differently on the same evidence": both sides are
    carried, addressed to the higher-ranked side's owner as ONE question
    naming the other analyst (`contradictionRouting`), never two requests
    and never a coin flip. Options of ONE deliverable never contradict each
    other -- they are the SAME analyst's own alternatives, a choice, not a
    disagreement -- and options of different classes are alternatives, never
    contradictions.

    `README.md`'s "Who decides what" section tells a reader this same rule,
    `T.anomaly`'s value included, and `SECURITY.md` says only that a person
    reviews every deliverable; a change to the rule or to `roles.yaml`'s
    threshold changes those too. A deliverable is posted by a person alone
    (`crew.Post`, whose one caller is `internal/web/work.go`, `@measured`
    `grep -rn 'crew.Post(' --include='*.go' .` 2026-11-02); its options are
    applied by this pass, for the classes and within the threshold above, or
    by the owner.

    The decision request's own body lists a multi-option deliverable's
    options as "choose at most one," not as a flat list, and carries a
    contradiction's note under the option it belongs to
    (`decisionRequestBody`). Its lapse date is a promise about ITSELF, never
    enforced: `WriteDecisionRequest` sets it once and a rewrite (a second
    pass, more options carried) leaves it exactly as it was
    (`crew.ExistingLapses` reads it back so the SAME pass that rewrites the
    body renders the SAME date) -- a promise "answer by X" whose X moved
    every rerun was the false promise heraldyx once made ("eventually times
    out") and had to retract. Once today is past that date the body says so
    ("Unanswered since X") rather than still inviting an answer ("Answer by
    X") -- `isStale`, a plain string comparison, because both are
    `"2006-01-02"` -- and heraldyx's and agent-passport's own sentences for
    `decision_requested` already say the same thing about themselves: "names
    a date after which it counts as lapsed; nothing enforces that date."
    There is no sweeper.

    Only the request's own owner, or an admin, may apply or refuse a carried
    option (`internal/web/decisions.go`'s `mayAnswerFor`, the same shape
    `roster.go`'s `mayManage` already holds for an agent's own owner);
    applying one marks the deliverable's other carried options `not_chosen`
    the same way `Apply` does for the supervisor's own act (same reason
    shape, `decided_by` the owner's own username); a refusal needs a reason,
    the same argument `Return` and `anomaly.Dismiss` already make, and
    refusing marks only that one option.

    *(gate: `TestADeliverableEndsInOptionsTheRoleMayName`,
    `TestAnOptionOutsideTheRoleIsRefusedAndReturned`,
    `TestAllowsNoOptionsIsFalseForAHandsUpOnlyRole`,
    `TestTheSupervisorDecidesItsOwnClassesAndCarriesTheRest`,
    `TestOnlyOneAlternativeOfOneDeliverableIsApplied`,
    `TestWhenTheTopRankedOptionIsHandsUpTheWholeChoiceIsCarried`,
    `TestAnOptionAboveTAnomalyIsCarriedNotApplied`,
    `TestARealAnalystsGuardNeverBlocksACloudFigure`,
    `TestApplyingOneCarriedOptionMarksItsSiblingNotChosen`,
    `TestOnlyTheOwnersStampAppliesAKeyDecision`,
    `TestADecisionRequestAsksOncePerOwnerPerSprint`, `TestARefusalNeedsAReason`,
    `TestContradictingOptionsAreCarriedAsOneQuestion`,
    `TestAgreeingOptionsOnTheSameAnomalyAreNotLinked`,
    `TestOptionsWithinOneDeliverableNeverContradict`,
    `TestASecondPassKeepsTheFirstLapseDateAndMarksItStale`,
    `TestOptionsBlockHostileInputs` (not JSON, an undefined class, a negative
    figure, 50 options, a 1 MB block, a string where an integer belongs), and
    `TestAScriptTagInAnOptionSummaryRendersAsText` for the seventh hostile
    input (rendered as text because `optionView`'s fields are never wrapped
    in `template.HTML`, unlike `Rendered`). `scripts/roles-are-bound.sh`
    holds every class `internal/finops/apply.go`'s table names to
    `roles.yaml`, the same generic `// class:` scan property 1 already
    applies across `internal/` and `tools/`, extended in effect by tagging
    this file's own switch rather than by a second, redundant check.
    `scripts/gates-have-teeth.sh`'s `options: an analyst's Post applies an
    option` case is B3-SPEC.md section 6's own words for the fault it
    plants: `work.go`'s `artifactAction("post")` marking an option applied
    alongside `crew.Post`, using only `internal/crew` (already imported
    there) because the property is that POSTING touches no option at all,
    not that a specific side effect ran. Three more mutants were planted by
    hand and reverted rather than kept as permanent cases, each named with
    the test that caught it in review of this feature's first version:
    applying every alternative of one deliverable instead of just the
    top-ranked one (`TestOnlyOneAlternativeOfOneDeliverableIsApplied`),
    keying the contradiction check by ordinal instead of artifact identity so
    one deliverable's own alternatives read as a contradiction with each
    other (`TestOptionsWithinOneDeliverableNeverContradict`), and dropping
    the `T.anomaly` check so an over-threshold figure applies silently
    (`TestAnOptionAboveTAnomalyIsCarriedNotApplied`).)*

28. **A fixture driver carries its desk in `Source`, the field every reader
    filters on.** `world.Drivers()` once wrote "planted fixture, event E02"
    there while `driversSection` (the packet) filters on `Source == desk`,
    so the "Drivers on this service and desk" section was empty for every
    seeded anomaly in every live run, and no test noticed because every
    packet test planted its own driver row with the desk already right.
    Found on 2026-09-02 by the owner, reading the code. The live apply path
    (`internal/finops.applyDriver`) always wrote the desk; the fixture now
    does too, and the packet is proven non-empty on the seeded estate itself.
    *(gate: `TestEveryFixtureDriverCarriesItsDesk` (every fixture driver's
    `Source` is one of the fixture's desks) and
    `TestTheSeededFixtureDriversReachThePacket` (E02's driver reaches
    `driversSection` and `packet()` after `estate.Seed`), both red on the
    old code. `@claude` 2026-09-02: both now live in
    `internal/deliver/fixture_drivers_test.go`, unrenamed, calling
    `driversSection` and `Packet(..., false)` in their new home -- B7 moved
    the packet builder there (invariant 29) after this invariant's own PR
    merged; the two names above are otherwise exactly as landed.)*

29. **A bench never hands an analyst the answer it is about to be scored
    against, and it never writes the thing it measures.** B7-SPEC.md.
    `internal/crew`'s investigator role owes "the cause, named, or 'none
    established' in those words" (`roles.yaml`'s own `owes` line); the
    generated fixture's registry knows the true cause of every planted
    driver event, which is what makes a number possible at all --
    `tools/bench` runs an analyst (or its own mock engine) on N such
    anomalies with the driver's label and kind stripped from the packet,
    scores whether the deliverable names the service, the day, the kind and
    a cause matching that label, and never inserts a task, an artifact, a
    charge or a journal row while doing it. `-live` is refused with either
    mock engine and, without it, any other engine is priced at that model's
    published rate and refused before a call, never after one.

    The packet builder moved to `internal/deliver` to make this possible at
    all: Go refuses to import a second `package main`
    (`import ".../tools/run" ... is a program, not an importable package`),
    so `tools/bench` could not otherwise build the exact packet
    `tools/run` sends. `Packet`'s new `hideDriver` boolean is the only
    behavioural change; `tools/run/packet.go`, `mandate.go`, `main.go` keep
    their old unexported names as one-line wrappers, so no other call site
    or test in that package changed.

    `call()` did NOT move, and `tools/bench` holds no caller of its own
    either, which a first version of this change got wrong: it read a key
    from the environment and spoke to the Anthropic wire directly, no
    gateway involved, exactly the second money path B6 closed by putting
    TokenFuse in `tools/run`'s own call path in the first place. Caught in
    review before merge (coordinator pass on PR #25, 2026-09-03) and
    removed rather than gated: `-live` with any engine but the two mocks
    now refuses outright, unconditionally, with the sentence "the bench is
    not wired through the TokenFuse gateway yet; a live run waits for the
    shared caller (one call path for tools/run and tools/bench, in
    internal/deliver)" -- naming the eventual fix without attempting it
    here. `tools/bench` holds no `net/http` import, no model-provider
    credential read, anywhere.
    *(gate: `TestBenchPacketHidesTheDriverLabelAndItsKind`,
    `TestBenchPacketHidesTheDriverOnTheOtherKnownCase` (`internal/deliver`,
    both real fixture cases: gcp/GKE and onprem/Batch cluster),
    `TestBenchWritesNothingToTheEstate` (`tools/bench`: every table's row
    count and the journal file itself, before and after a full scoring
    run), `TestLiveWithARealEngineRefusesUntilTheSharedCallerExists` (the
    refusal fires before the store opens) and
    `TestNoFileInThisPackageCanMakeAnHTTPRequest` (every non-test file
    under `tools/bench`, scanned for the literal substrings, the same way
    `tools/run/main_test.go`'s `TestThisBinaryCannotSpend` proves it about
    `main.go`). `TestScoreJudgesTheNamedCauseNotTheWholeBody` holds the
    companion property a hidden driver would otherwise make pointless: the
    scorer judges the EXTRACTED named cause, not whether the label's own
    words appear anywhere in the deliverable's body, so an analyst cannot
    score a match by echoing its own task description back.
    `scripts/gates-have-teeth.sh` plants and catches three mutants, named in
    B7-SPEC.md section 5: leaving the `driver:` line and the drivers
    section in a hiding-mode packet, scoring cause by substring of the
    whole deliverable instead of the named cause, and summing a run's cost
    from cents rounded per case instead of micro-dollars rounded once at
    the total (the `finest-unit-per-row-round-once-at-the-aggregate`
    principle invariant 25 already holds for `ai_calls`). `ensureSeeded`
    itself carries the same shape of fault, caught the same review pass:
    it ran detection against ANY store, seeded by this call or not, so an
    existing store (a live console's own data, or charges newer than
    whatever detection last ran) gained anomaly rows it never asked for.
    `estate.Seed`'s own return value now says whether this call created
    the charges; detection and roster DATA run only then, while both
    schemas (`crew.Schema`, `crew.RosterSchema`) are created unconditionally
    because CREATE TABLE IF NOT EXISTS adds no row, proven by
    `TestBenchDoesNotDetectAgainstAnExistingStore`: an existing store's own
    anomaly count, before and after a bench run against it, equal.)*

30. **Memory is appended last, and the cap cuts from the end, so memory is
    always what yields first, never the anomaly, the series, the drivers,
    the team's month or the last posted explanation that precede it.**
    B8-SPEC.md section 2. An analyst's packet now also carries its OWN last
    three posted deliverables on this desk (`ownHistorySection`), newest
    first, each with the task it answered, the first 240 bytes of its body
    and the fate of every option it ended in ("applied by X", "refused by X:
    reason", "not chosen (reason)", "still waiting on X" for a carried
    option, "open" otherwise); and `driversSection`'s own window widened
    from 90 days to 180 ("last six months"), capped at 24 rows, newest
    first, with a trailing "and N more" line when it is cut, so an
    unbounded registry cannot itself grow past the packet's own bound. The
    order this is held by is the WHOLE mechanism, and it is one line:
    `Packet()` appends `ownHistorySection` after every other section, and
    `BoundBytes` cuts bytes off the END of the joined sections once the 12
    KiB cap is reached, so whatever is appended last is trimmed first, and
    everything appended earlier is untouched unless that alone is not
    enough. Nothing else about the cap changed; making this order explicit,
    in the one place it is decided, is this invariant. C7-SPEC.md extends
    the list of sections this holds for: `aiSpendSection` and
    `unitEconomicsSection` (invariant 34) are appended in the same tier as
    `reportingSection` and `forecastingSection`, after the anomaly and
    before `ownHistorySection`, so memory still yields first under the cap
    even on the AI desk. `ownHistorySection`
    is skipped ENTIRELY, not merely trimmed, when `hideDriver` is true: a
    past posted deliverable's own option can name the very driver a bench
    run is hiding (a recurring cause explained before is exactly the case
    memory exists for), so memory of past answers on the same desk is
    itself an answer key. Coordinator review of PR #27 found both this and
    `waitingOwner` (below) reading the wrong table.
    *(gate: `TestOwnHistoryNeverCrowdsOutTheAnomalyUnderTheCap`
    (`internal/deliver`), which forces a packet over 12 KiB on a real
    anomaly and requires the anomaly section whole, the history section's
    newest entry present, its oldest entry missing, and the packet ending in
    the truncation note; `TestAISpendAndUnitEconomicsYieldBeforeMemoryUnderTheCap`
    holds the same property for C7's two additions, forcing the cap with a
    real AI-desk import and a long run of past posted deliverables and
    requiring the AI spend section whole. `TestOwnHistoryShowsTheAnalystsOwnLastPostedDeliverable`,
    `TestOwnHistoryShowsExactlyThreeNewestFirst`,
    `TestOwnHistoryHidesAnotherAnalystsDeliverableOnTheSameDesk`,
    `TestOwnHistoryHidesTheSameAnalystsDeliverableOnAnotherDesk` and
    `TestOwnHistoryShowsTheFateOfEveryOptionState` hold the section itself;
    `TestDriversSectionReachesOneHundredTwentyDays` and
    `TestDriversSectionCapsAtTwentyFourWithAndNMore` hold the widened
    window; `TestBenchHidingModeOmitsOwnHistoryEntirely` holds the hiding
    case, planting a past option that names the current anomaly's own
    driver and requiring it absent from a hidden packet and present in a
    shown one. `scripts/gates-have-teeth.sh` plants four mutants, named in
    B8-SPEC.md section 4: own history shown for any author, not scoped to
    the analyst; an option's fate line dropped; the drivers window kept at
    90 days; and memory prepended instead of appended, so it is protected
    rather than trimmed first.)*

31. **No clock-driven run spends without the console's switch AND the
    ceiling, both a person's act.** B5-SPEC.md. The cluster ships
    `costcrew-crew` as a CronJob with `suspend: false`
    (`stack-k8s/manifests/49-costcrew.yaml`), so it fires on its schedule every
    day, and firing is not spending (`@measured` `git -C stack-k8s show
    origin/main:manifests/49-costcrew.yaml | grep -n suspend`, 2026-11-04:
    `suspend: false`, set by stack-k8s `8449168` on 2026-09-03, "un-suspend the
    crew CronJob, gated by cadence"; it was `true` when this invariant was first
    written). stack-single has no routine for it at all today (`@claude`
    2026-09-03: read looking for one, per the spec's own instruction to read
    it; none exists, contrary to what a cursory read of that manifest's
    comment history might suggest -- the comment there only cites
    `costcrew-crew` as PRECEDENT for `idryx-detect`'s own shape). The CronJob's
    `suspend` field is a platform act and stays one; this
    invariant is about the SECOND switch, inside the store, that a routine
    firing on the platform's clock still has to clear. `tools/run -due`
    refuses unless `crew.CadenceSettings` reads `cadence.enabled` on, re-read
    a second time immediately before creating or running anything (a person
    switching it off between the two must still stop the run), and never
    creates a sprint or a task when it refuses. The ceiling it runs under is
    the SMALLER of `-ceiling` and the console's own `cadence.ceiling_cents`
    (default 0, which is off by another name), named together in every
    refusal so a person reading the log knows which one bound it. `/cadence`
    is the only writer of the switch (`crew.SetCadence`, journaled as
    `cadence_set` with the actor, the same way `budgets_set` already is); the
    runner only ever reads it. The due list itself comes from
    `crew.CadenceDue`, exported from `plan.go`'s own `proposeCadenceDue` so
    the plan, the console page and the runner route through one function and
    cannot disagree about what is due, and pricing (`deliver.WorstCaseMicros`,
    `deliver.EstimateWorstCase`) is likewise one shared formula so the
    console's preview price and the runner's own preflight price cannot
    drift apart -- `internal/web` cannot import `tools/run` to call its
    `price()` directly, the same "package main" restriction B7 already
    documents for `internal/deliver`.
    *(gate: `TestDueWithTheSwitchOffExitsTwoAndCreatesNothing`,
    `TestDueRefusesBeforeAnyCallWhenWorstExceedsTheCeiling`,
    `TestDueDryRunPrintsAndWritesNothing`, `TestDueLiveCreatesRunsAndEmitsCrewRan`,
    `TestASecondDueLiveTheSameDayIsIdempotent`,
    `TestDueRunsWhenTheCeilingExactlyEqualsTheWorstCase`,
    `TestDueRefusesWhenCadenceCeilingCentsIsZero`,
    `TestDueRefusesANegativeCeilingFlag`, `TestDueOnGarbageSettingsRefusesAsOff`,
    `TestDueRefusesWhenTheSwitchIsFlippedOffBetweenPreflightAndExecution` and
    `TestCrewRanCostSumsMicrosBeforeAnyRounding` in `tools/run`;
    `TestCadenceDueMatchesWhatProposeAlreadyProducesForCadence`,
    `TestCadenceDueNeverListsAnOnRequestAnalyst`,
    `TestCadenceSettingsDefaultsToOff`, `TestSetCadenceThenCadenceSettingsRoundTrips`,
    `TestSetCadenceRefusesANegativeCeiling` and
    `TestCadenceSettingsOnGarbageReadsAsOff` in `internal/crew`;
    `TestCadenceGETRendersTheSwitchAndTheDueList`,
    `TestCadencePOSTFlipsTheSwitchAndJournalsTheActor`,
    `TestCadencePOSTRefusesAViewer`, `TestCadencePOSTRefusesANegativeCeiling`
    and `TestCadenceShowsTheLastThreeCrewRanEvents` in `internal/web`.
    `scripts/gates-have-teeth.sh`'s `due: skip the switch check` case plants
    the mutant named in B5-SPEC.md section 7 on the SOURCE LINE both the
    preflight and the re-read share (`if !enabled {`, disabled in both
    places at once, because disabling only one leaves the other catching
    it); the other three named mutants -- comparing the worst case against
    `-ceiling` alone, rounding cost per task before summing, and emitting
    `crew_ran` before the run instead of after -- were planted by hand and
    reverted rather than kept as permanent cases, each caught by one of the
    tests above, the same shape invariant 27's own history already
    describes for this repository.)*

32. **A live model call, from either binary, goes through exactly one door.**
    B6B-SPEC.md. Invariant 29 named the hole this closes: `tools/bench` had
    briefly grown its own private Anthropic caller (a key read from the
    environment, no gateway), the second money path B6 had already closed
    once by putting TokenFuse in `tools/run`'s own call path, and coordinator
    review of PR #25 removed it rather than gate it, leaving `-live` refused
    outright until "the shared caller exists". It now does:
    `internal/deliver.Call` (`internal/deliver/call.go`), one exported
    function over one exported `Gateway` type, holding everything that used
    to spend money in `tools/run/live.go` -- the three engine bodies, the
    Anthropic request builder and its `x-fuse-*` headers, the 402 refusal
    parse. `tools/run`'s own `call()` is now a one-line wrapper over it (the
    same move `packet()` and `prompt()` made in B7); `gatewayHeaders` and
    `callResult` are now type ALIASES of `Gateway` and `Result`
    (`type gatewayHeaders = deliver.Gateway`), not new types, so every
    existing `gatewayHeaders{...}` literal in this package's own tests
    needed no change at all. `tools/bench` gains the identical `-gateway`
    flag, the identical validation (`deliver.NormalizeGateway`, before the
    store opens, same wording as the runner's own boundary), and a new file,
    `tools/bench/gateway.go`, whose `scoreLive` calls `deliver.Call` once
    per selected case, carrying one run id (minted once per bench
    invocation, `bench-<unix>`, the same shape `bus.go`'s own `newRunID`
    mints for a crew run) and one budget (the whole run's own worst case,
    the same "no per-task guard, use the run figure" fallback
    `GatewayBudgetUSD` already gives), with a distinct agent id per case
    (`stack.AgentURI(host, analystName)`). `-live` with a real engine and no
    `-gateway` refuses before the store opens, naming the flag; `Call`
    itself refuses before any request when the gateway is on but the run id
    or the agent id would be empty, which covers both binaries at the one
    place that actually builds the request, rather than a duplicated
    preflight check in each.

    Coordinator review of PR #29, 2026-09-03, found one more: the first
    version minted `host` as `""`, `stack.AgentURI`'s own default
    (`costcrew.local`) regardless of what trust domain the console this
    bench stands in for actually runs under, so TokenFuse would have filed a
    live bench run's spend under an agent id the installation's own bus
    would not recognise as itself. Fixed by transplanting the runner's own
    pairing: `-stack-host` (`tools/bench/main.go`, same help text as
    `tools/run`'s), required whenever `-gateway` is set -- refused before
    the store opens, naming both flags -- the identical shape `openBus`
    already holds between `-stack-events` and `-stack-host` in `tools/run`.
    `gatewayFor` and `scoreLive` both take `host` as a real argument now.

    What did NOT move, on purpose: `execute()`, `runBudget`,
    `gatewayHeadersFor` and the bus all stay in `tools/run` -- a run's own
    orchestration, not part of making one call. Nor did `loop.go`'s own
    `anthropicRound`/`openRouterRound`: a separate, pre-existing
    implementation from B2 that already duplicated the Anthropic wire
    independently of `call()` (its own package comment has said so since
    then), and the ONLY place production reaches `call()`/`Call` for
    is `bedrock` or an engine outside the tool loop -- anthropic and
    openrouter traffic in `tools/run` goes through `loop.go`'s own
    request-building, untouched by this move, which is also why
    `gateway_test.go`'s three `execute()`-based tests
    (`TestAGatewayCallCarriesTheAnalystsIdentity` and its two neighbours)
    stayed in `tools/run` unedited: they exercise that path, not `call()`'s.
    *(gate: `TestNoFileInThisPackageCanMakeAnHTTPRequest` (`tools/bench`,
    unchanged in substance, now proven against a package that actually has
    something to call) and `TestLiveDotGoHoldsNoWayToMakeAnHTTPRequestAnyMore`
    (`tools/run`, new: `live.go` alone, not the whole package, since
    `loop.go` legitimately keeps its own `net/http` import for the reason
    above); `TestLiveWithGatewaySendsTheThreeFuseHeaders` (`tools/bench`,
    against a fake gateway, both of the fixture's two known cases, proving
    one run id shared and one agent id each); `TestAnEmptyRunIDRefusesBeforeTheCall`
    and `TestAnEmptyAgentIDRefusesBeforeTheCall` (`internal/deliver`);
    `TestGatewayForBuildsThePerCaseGateway` and its empty-URL neighbour
    isolate the bench's own per-case builder directly, the same
    "isolate the layer" reasoning invariant 26 already gives.
    `TestLiveRefusesWithNoStackHost` and `TestLiveWithStackHostMintsTheAgentIdUnderIt`
    (`tools/bench`) hold the `-stack-host` fix: the fake gateway is never
    dialled with no `-stack-host`, and with one given the agent id is minted
    under it, checked by exact string (`agent://example.test/investigator-gcp`)
    rather than only by prefix.
    `scripts/gates-have-teeth.sh` plants a second `net/http` import (as a
    comment -- a real, unused import would not compile, and would be judged
    BROKEN rather than CAUGHT) under each binary and requires its own
    structural test to catch it. Two mutants named in B6B-SPEC.md section 4
    were planted by hand and reverted rather than kept as permanent cases:
    dropping one `x-fuse-*` header from `anthropicRequest`, caught by
    `TestAGatewayRequestCarriesTheThreeHeadersAndNeverInventsAParent` and,
    end to end, by the bench's own header test; and `gatewayFor` returning
    an empty URL regardless of what it was given, caught by
    `TestGatewayForBuildsThePerCaseGateway` directly and, end to end, by the
    bench's own header test failing on an attempted call to the real
    Anthropic API (a 401, no key being real) rather than the fake server --
    proof of exactly the unmetered-call failure mode this invariant
    exists to prevent. A third mutant B6B-SPEC.md names conditionally,
    "parse usage with a cap and no truncation flag", does not apply: no
    such cap exists anywhere in this call path, before or after the move,
    checked by reading `live.go` and grepping the module for one.)*

33. **The supervisor's own model answer is validated against the
    deterministic plan and the roster before it is ever shown, and a refused
    answer is shown WHOLE with the reason, never partially applied.**
    B4-STEP-TWO-SPEC.md. `POST /sprint/plan/ask` prices the one call
    (`deliver.PlanWorstCase`, the packet actually being sent, not
    `EstimateWorstCase`'s own task packet -- see that function's own comment
    for why the literal cross-reference in the spec is not what this calls)
    against the supervisor's own `PerTask` and refuses before making it when
    the worst case is over; refuses with one sentence when no TokenFuse
    gateway is configured, tools/bench's own `-live` rule ("the bench's
    spend must be metered exactly like the crew's") rather than tools/run's
    more permissive one, because a browser click that can spend real money
    must never fall back to an unmetered direct call; makes the call through
    `deliver.Call`; and validates the answer (`crew.ValidatePlanAnswer`)
    against the deterministic plan's own items and the roster: a `ref` in
    range and named at most once, an `assignee` active, holding the item's
    own `Skill` (set only where routing genuinely chose among skill
    candidates -- `crew.PlanItem.Skill`, new on this step, empty for every
    item routed by identity rather than skill, which is why an item with no
    `Skill` can never be reassigned to somebody else at all) on the item's
    own desk, with headroom this month, `budget_cents` at most that
    analyst's own `PerTask` and at most the deterministic item's own budget,
    a `why` non-empty and at most 240 bytes. The cost -- real for a call
    that was made, zero for a refusal before one -- is rounded up once
    (`crew.SettlePlanAsk`, "up, never down", the same rule `SettleLiveSpend`
    already holds) into a small dedicated ledger (`plan_asks`) keyed by
    calendar month rather than a task, because this call is made BEFORE the
    sprint it plans is ever approved and so has no `sprints` row for
    `SpendInMonth`'s existing tasks-JOIN-sprints query to find; `SpendInMonth`
    adds that ledger in, additively, so the supervisor's own plan-ask spend
    reads through the SAME function every other headroom check already
    calls. The person approves either plan through the SAME, unchanged
    `crew.Approve`: the model's plan is never persisted server-side across
    the ask/approve round trip -- its own raw answer text travels in a
    hidden form field, escaped by `html/template` on the way out, and
    `POST /sprint/plan/approve-model` re-validates it from scratch against a
    freshly computed deterministic plan and roster before building the
    `crew.Plan` `Approve` receives, the same two-step preview/apply shape
    `internal/web/intake.go` already uses, rather than trusting a stored
    copy of what an earlier moment accepted.
    *(gate: `TestARerouteToAnActiveHolderOfTheSameSkillIsAccepted`,
    `TestAnItemWithNoRefIsRefusedWhole`, `TestARouteToASuspendedAnalystIsRefused`,
    `TestABudgetRaisedAboveTheDeterministicItemIsRefused`,
    `TestARouteToAnAnalystWithNoHeadroomIsRefused`,
    `TestARouteToAnAnalystWithoutTheItemsSkillIsRefused`,
    `TestARouteOffTheItemsDeskIsRefused`, `TestAnUnroutableItemCannotBeReassigned`,
    `TestAnUnroutableItemKeepingTheSameAssigneeIsAccepted`,
    `TestZeroItemsIsALegalAnswer`, `TestEveryDeterministicItemCanBeDropped`,
    `TestTheSameRefTwiceIsRefused`, `TestAWhyOfExactly240BytesIsAcceptedAnd241IsRefused`,
    `TestPlanAnswerHostileInputs` (not JSON, 1 MB, a string where ref's or
    budget_cents' integer goes, more items than the deterministic plan has),
    `TestAScriptTagInWhySurvivesUnchanged`, `TestNoPlanBlockAtAllIsNotFound`
    in `internal/crew`; `TestPlanPacketCarriesTheGoalVerbatim`,
    `TestPlanPacketNumbersItemsFromOne`,
    `TestPlanPacketRosterLineListsOnlyActiveAnalysts`,
    `TestPlanPacketCarriesTheSupervisorsJobDescription`,
    `TestPlanPacketNeverTrimsTheJobDescriptionEvenWhenOverflowing`,
    `TestPlanPromptAsksForAFencedPlanBlock`, `TestPlanWorstCaseGrowsWithTheRealPacket`,
    `TestPlanWorstCaseOnAnUnknownEngineIsNotPriced` in `internal/deliver`;
    `TestSettlePlanAskLandsInSpendInMonthForSupervisor`,
    `TestSettlePlanAskRefusedStillSettlesWhateverItCost`,
    `TestSettlePlanAskWithZeroMicrosAddsNothingMeasurable`,
    `TestSpendInMonthStillSumsOrdinaryTaskSpend`, `TestTwoPlanAsksInOneMonthAccumulate`,
    `TestAPlanAskInADifferentMonthDoesNotLeak` in `internal/crew`;
    `TestAskPlanAcceptsAValidRerouteAndShowsBothPlans`,
    `TestAskPlanShowsARefusedAnswerWhole`, `TestAskPlanRendersAScriptTagAsText`,
    `TestAskPlanRefusesWithNoGatewayConfigured`,
    `TestAskPlanRefusesBeforeAnyCallWhenWorstExceedsPerTask`,
    `TestAskPlanRefusesAViewerAndAMissingCSRFToken`,
    `TestApproveModelPlanCreatesATaskWithTheModelsOwnBudget` in `internal/web`;
    `TestDueNeverCallsThePlanner` in `tools/run`, reading this package's own
    source for the four symbols this step added the way
    `TestThisBinaryCannotSpend` already reads `main.go` for a credential.
    `scripts/gates-have-teeth.sh` plants and catches the four mutants
    B4-STEP-TWO-SPEC.md section 6 names: accepting an item without a ref,
    skipping the headroom check, letting `budget_cents` go up, and charging
    the settled cost to nobody.)*
34. **The AI desk's own figures are real, not generated, and a query
    against them reaches only `ai_calls`.** C7-SPEC.md. `ai-spend`'s packet
    (`aiSpendSection`) and `unit-econ-ai`'s (`unitEconomicsSection`), both in
    `internal/deliver/packet.go`, read `ai_calls` directly rather than the
    daily `charges` ledger: this month's calls grouped by agent
    (`ResourceId`) and by model, cost in Micros summed once and never
    rounded per call (invariant 25), the blocked count named as the guard's
    saving rather than folded into cost, the estimated share of
    `x_cost_basis`, and (for `unit-econ-ai`) a cost per outcome per agent
    with the denominator named, or, for an agent that spent and tagged
    nothing, said plainly rather than invented. Neither section takes a desk
    argument: `ai_calls` has no desk column at all, by construction, and
    both are omitted entirely -- not a header over nothing -- until real
    spend has landed, gated by the skills only these two roles hold
    (`ai-spend-analysis`/`token-economics`/`model-routing-review`,
    `unit-economics`/`cost-per-outcome`), the same convention every other
    skill-gated section in that file already follows.
    `cost-per-outcome` (`internal/finops/kpi.go`, `CostPerOutcome`) is the
    same figure at the whole-desk grain: every agent that spent this month
    contributes its WHOLE cost to the numerator and every outcome any of
    them tagged contributes one to the denominator, so an agent that spent
    and tagged nothing still counts in the cost rather than being quietly
    excluded from a ratio that would otherwise look better for having
    counted less; it reports once any outcome exists and refuses -- naming
    the count of agents that spent and set none -- only when nothing does,
    replacing the unconditional refusal this KPI carried before this step.
    `agent-attribution` is unchanged: it already read this correctly (proven
    by `TestAgentAttributionKPIBecomesComputedAfterAnImport`, from B0, and,
    for the half that test leaves untried -- real spend landing on a
    different desk first -- by `TestAgentAttributionRefusesWithRealAWSSpendAndNoRealAISpend`,
    which plants a real `aws` charge directly since no connector in this
    repository writes one today).
    `ai_calls_query` (`tools/run/ai_calls_query.go`) is `charges_query`'s own
    shape -- the same identifier allow-list scan against `sqlite_master`,
    `WITH` banned unconditionally, the same read-only connection and forced
    `LIMIT` -- scoped to `ai_calls` alone, and granted by `figures-read`
    rather than `sql-readonly`: both AI desk roles already hold
    `figures-read` to read `ai_calls` at all (`roles.yaml`'s own `reads`
    line for each), and `sql-readonly` stays `charges_query`'s own broader
    right over `charges`, `drivers` and `attribution`, untouched by this
    step. `charges_query.go` itself is byte-for-byte unchanged: three of its
    own `gates-have-teeth.sh` cases plant their mutant by an exact literal
    match against that file's text, and a refactor sharing the allow-list
    check between the two tools would have silently broken all three (their
    mutation would find nothing to replace and report BROKEN, not a caught
    fault) -- so `ai_calls_query.go` calls every table-agnostic helper
    `charges_query.go` already exports (`tokenizeSQL`, `identifierTokens`,
    `tablesInSQL`, `realTableNames`, `wrapWithLimit`, `chargesCellString`,
    `renderChargesTable`, `startsWithSelect`, the banned-keyword and `WITH`
    regexes) rather than copying them, and writes out only the two checks
    that actually depend on which table is allowed.
    *(gate: `TestAISpendSectionNamesTheAgentAndTheModel`,
    `TestAISpendSectionCountsBlockedCallsAsTheSaving`,
    `TestUnitEconAIPacketNamesCostPerOutcomeFromTheFixture`,
    `TestUnitEconAIPacketNamesAgentsWithCostAndNoOutcome`,
    `TestAISpendSectionWithOneCallThisMonth`,
    `TestAISpendSectionCapsAtTenWithAndNMore`,
    `TestAISpendSectionStaysBoundedWithAHugeOutcomeValue`,
    `TestPacketOmitsAIDeskSectionsWithoutTheSkill` and
    `TestAISpendSectionEmptyWithoutRealData` (`internal/deliver`) hold the
    two sections; `TestAIByModelCountsCallsTokensCostAndBlocked`,
    `TestOutcomeCountsByAgentCountsOnlyNonBlockedTaggedCalls`,
    `TestBasisCountsSplitsSettledEstimatedBlocked`,
    `TestCostPerOutcomeReportsOnceAnyOutcomeExists`,
    `TestCostPerOutcomeCountsAnAgentWithCostAndNoOutcome`,
    `TestCostPerOutcomeRefusesWithACountWhenNoOutcomeExists`,
    `TestCostPerOutcomeRefusesOnAnEmptyMonth`,
    `TestCostPerOutcomeSumsMicrosExactlyNotCentsPerRow`,
    `TestCostPerOutcomeKPIReportsAfterTheFixtureImport`,
    `TestCostPerOutcomeKPINotesPartialCoverage` and
    `TestCostPerOutcomeKPIRefusesWithACountBeforeAnyImport` (`internal/finops`)
    hold the KPI and its queries -- the last of these is also the regression
    this step's own red-first pass found: `CostPerOutcome`'s first version
    queried `ai_calls` unconditionally and turned a store with no `ai_calls`
    table at all (which `TestAgentAttributionKPIBecomesComputedAfterAnImport`
    already builds, for its own "before" half) into a hard error for the
    WHOLE KPI library, exactly the failure mode this file's own header
    already warns `KPIs()` against; `aiCallsTableExists` fixed it.
    `TestAICallsQueryHostileInputs` reuses `TestChargesQueryHostileInputs`'
    own list verbatim, adjusted for the different allow-list (every case
    naming `charges` as the allowed table now names `ai_calls`; `charges`
    itself becomes a must-refuse case), plus the two hostile cases this step
    names by name (a `ResourceId` with a quote in it, reached as a string
    literal rather than a table reference; a 1 MB `x_outcome` value, refused
    on size); `TestAICallsQueryAnswersOverAICallsAndRefusesCharges` is the
    same property end to end through the dispatcher;
    `TestAICallsQueryIsGrantedByFiguresReadNotSQLReadonly` and
    `TestAICallsQueryRefusesAnAnalystWithNoRights` hold the right (`tools/run`).
    `scripts/gates-have-teeth.sh`'s `ai_calls_query: drops its table
    allow-list` case plants this step's own named mutant (`if
    !aiCallsAllowedTables[tb] {` -> `if false {`) against
    `TestAICallsQueryHostileInputs`; the sum-cents-per-row mutant (rounding
    each agent's cost to its own nearest cent before summing, rather than
    summing exact Micros once) and the count-blocked-as-cost mutant
    (dropping `-r.BlockedCalls` from `CostPerOutcome`'s "did this agent
    spend" gate, so a blocked-only agent is counted as having spent and
    tagged nothing) were planted by hand and reverted rather than kept as
    permanent cases, caught by `TestCostPerOutcomeSumsMicrosExactlyNotCentsPerRow`
    and `TestCostPerOutcomeCountsAnAgentWithCostAndNoOutcome` respectively --
    the same shape invariants 26, 27 and 31's own history already describes
    for this repository, named in the PR body with the exact diff and the
    failing test's output.)*
35. **A chargeback period's close carries real weight now: the packet the
    chargeback analyst reads is built from the SAME allocation this console
    renders on its own pages, `allocation.rule` is refused without a
    structured target naming which rule and method, and applying
    `period.close` queues the statements rather than only freezing a
    number.** C2-SPEC.md. `@decided 2026-09-02`, the ask this step serves:
    replace the people in these roles more fully -- a chargeback
    analyst's last three days of the month: reconcile, allocate, freeze,
    send the statements, answer the arguments.

    `internal/deliver.closePackSection` triggers on the ROLE (the
    chargeback-analyst family, via `crew.RoleForDesk`) and the task's own
    TITLE naming a period (`\d{4}-\d{2}`, the same shape `finops.Allocate`'s
    own period key already uses), because this family's single `cadence`
    line in `roles.yaml` -- "weekly, and the close pack monthly" -- covers
    two different kinds of task on the SAME analyst, and only the title
    tells the packet builder which one it is looking at. It reads
    `finops.Allocate`, `finops.Rules`, the new `finops.UnallocatedPots`
    (each unallocated pot with the RULE id, or none, that left it there --
    `Allocate`'s own inline rule resolution, extracted into `ruleFor` so the
    two can never disagree about which pot is unallocated or why) and
    `finops.TrueUpFor`, and the new `finops.InvoiceReconciliation` (grouping
    a period's `charges` by `invoice_id`, cents-exact, with one sentence --
    "no invoice column is loaded" -- when not one row carries one). It is
    appended in `Packet()` after the anomaly-related sections and before
    `ownHistorySection`: "yields before memory, after the anomaly" is
    C2-SPEC.md's own words for that exact place, and invariant 30's own
    ordering (memory appended last, so it is always what yields first once
    the cap is reached) is otherwise unchanged.

    `allocation.rule` options now carry a `target` object (`{"rule_id",
    "method", "share"}`, `crew.Option.Target`, a new nullable
    `artifact_options.target` column -- `crew.EnsureOptionTarget` migrates
    an installation from before it) and `crew.ValidateAndSaveOptions`
    refuses the WHOLE deliverable's options, the same way an
    out-of-vocabulary class already does, when that class's target is
    absent, malformed, or carries a `share` outside 0 to 1 -- structural and
    range checks only, because whether `rule_id` actually names a rule, and
    whether `method` is one `finops.SetRule` accepts, both need
    `internal/finops`, which already imports this package (`apply.go`), so
    the reverse import would cycle; those two are refused instead when the
    option is actually APPLIED, by `finops.SetRule`'s own existing checks,
    reused rather than duplicated. `internal/finops.Apply`'s `case
    "allocation.rule"` decodes the target with its own local type and calls
    `finops.SetRule`; a target that fails to decode, or is simply absent (an
    option saved before this feature existed, or a direct caller bypassing
    the save-time gate the way `TestApplyAnUnwiredClassIsRecordedOnly`
    already does for other classes), is left exactly as "recorded only"
    always was -- no error, nothing invented. `budget.set` and
    `explainer.publish` are unchanged, still recorded-only, for the same
    reason `apply.go`'s own comment already gives.

    Applying `period.close` -- always the OWNER's stamp: its `roles.yaml`
    owner is `owner`, so the supervisor's own auto-apply pass never reaches
    it regardless of the figure, and it is always carried into a decision
    request -- freezes the period (unchanged) and then queues one task per
    (source, team) row of the period JUST frozen, titled to name the team,
    its desk and the period, assigned to `"reporter-"+source` when that
    analyst is on the roster (`reporter-aws`, `reporter-gcp`,
    `reporter-azure`, `reporter-onprem` today; a desk with none, `ai` and
    `saas` today, is skipped rather than queued to nobody) so that analyst's
    own `commentary.showback` duty (`roles.yaml`'s `reporter` family) has a
    task to answer. `crew.EnsureTask` is `EnsureSupervisorTask`'s own
    find-or-create shape (dedupe key: sprint, assignee, title), generalised
    rather than copied a second time, and `EnsureSupervisorTask` itself is
    now a one-line call through it. No statement is SENT by this console:
    queuing the task is the whole of what "send the statements" means here,
    and the reporter's own deliverable, once written and stamped, is what a
    person actually sends.
    *(gate: `TestClosePackSectionAppearsOnAChargebackTaskNamingAPeriod`,
    `TestClosePackSectionAbsentWithoutAPeriodInTheTitle`,
    `TestClosePackSectionAbsentForANonChargebackRole`,
    `TestClosePackSectionNamesNoPreviousClose`,
    `TestClosePackSectionSaysNothingHasMovedSinceTheClose`,
    `TestClosePackSectionShowsTheTrueUpWhenSomethingMoved`,
    `TestClosePackSectionSaysNoInvoiceColumnIsLoaded`,
    `TestClosePackSectionReconcilesInvoicesWhenPresent`,
    `TestClosePackSectionComesBeforeMemoryInThePacket` for the packet
    section (the true-up's three branches -- a real delta, a close with
    nothing since, no previous close at all -- each now own a test, where
    only the third did before this fix);
    `TestUnallocatedPotsSumToTheAllocationsOwnUnallocatedTotal`,
    `TestUnallocatedPotsNameTheRuleThatLeftEachOne`,
    `TestUnallocatedPotsNameNoRuleWhenNoneCoversTheCategory`,
    `TestInvoiceReconciliationSaysNoColumnIsLoadedWhenNoneIs`,
    `TestInvoiceReconciliationGroupsByInvoiceToTheCent`,
    `TestInvoiceReconciliationIsCentsExactWhereFloatWouldLoseACent` for the
    two new `internal/finops` readers; `TestAllocationRuleWithNoTargetIsRefused`,
    `TestAllocationRuleTargetHostileInputs` (a share of 1.5, a negative
    share, a 1 MB target -- caught by the existing 64 KiB whole-block cap
    rather than a second one, a missing/zero/negative `rule_id`, no
    `method`), `TestAllocationRuleTargetIsAcceptedEvenWithAnUnknownRuleId`,
    `TestAllocationRuleWithAValidTargetIsSaved` for the save-time gate;
    `TestApplyAllocationRuleWithATargetCallsSetRule`,
    `TestApplyAllocationRuleWithNoTargetIsANoOp`,
    `TestApplyAllocationRuleWithAnUnknownRuleIDFails` for the apply-time
    wiring; `TestSavingAnAllocationRuleOptionNeverAppliesItBeforeAnyStamp`
    (`tools/run`, where `saveDraft` calls `crew.ValidateAndSaveOptions` and
    is the one place a save-time wiring mistake could actually reach
    `internal/finops`, since `tools/run` already imports both) for the
    ordering between saving a proposal and an owner's stamp applying it;
    `TestApplyPeriodCloseQueuesOneReporterTaskPerTeam`,
    `TestApplyPeriodCloseQueuesATaskForATeamWithZeroAllocatedShare`,
    `TestApplyPeriodCloseSkipsADeskWithNoReporter` for the statements;
    `TestChargebackPageShowsTheLastCloseBesideTheLive`,
    `TestChargebackPageSaysNoPreviousCloseWhenNoneExists` for the page;
    `TestFocusReaderCarriesInvoiceIdWhenTheColumnIsPresent`,
    `TestFocusReaderLeavesInvoiceIdNullWhenTheColumnIsAbsent`,
    `TestEnsureFocusSchemaAddsInvoiceIdColumns` for the FOCUS reader's own
    optional column. `scripts/gates-have-teeth.sh`'s `C2: accept a
    target-less allocation.rule` case plants exactly the fault its name
    says: disabling the save-time target check in
    `crew.ValidateAndSaveOptions` so an `allocation.rule` option with no
    target is written anyway. The other two mutants C2-SPEC.md section 4
    names are each named here with the test that catches them, planted by
    hand and reverted rather than kept as permanent cases, the same shape
    invariant 27's own history already describes for this file: reconciling
    a period's invoices through a `float64` dollar accumulator
    (`sum += float64(cents)/100.0` per row, converted back with no rounding
    at all) instead of `InvoiceReconciliation`'s own SQL `SUM(billed_cents)`
    in integer cents, caught by
    `TestInvoiceReconciliationIsCentsExactWhereFloatWouldLoseACent` -- a
    fixture chosen BECAUSE it breaks that arithmetic (29 and 57 cents under
    one invoice: the exact sum is 86, the mutant's is 85), unlike a
    round-half-up float64 accumulator, which this repository's own
    `TestCostIsNeverParsedThroughFloat64` (invariant 25) already shows can
    be exact at everyday amounts and would not have gone red on this same
    fixture; and applying `allocation.rule`'s target immediately inside
    `saveDraft`, right after `ValidateAndSaveOptions` reports the option
    saved rather than refused, instead of waiting for the owner's own POST
    to `/option/.../apply` (`internal/web/decisions.go`'s `optionAction`,
    the only production caller of `finops.Apply`), caught by
    `TestSavingAnAllocationRuleOptionNeverAppliesItBeforeAnyStamp`:
    `internal/crew` cannot import `internal/finops` at all (`apply.go`
    already imports `crew`, so the reverse would cycle), so this exact
    mistake cannot even compile inside `ValidateAndSaveOptions` itself, but
    `tools/run` imports both, and `saveDraft` is where a wiring mistake
    written there instead actually would.)*
36. **A refused KPI in the executive pack reads as a refusal, never as a
    zero, and explainer.publish is no longer text only.** C8-SPEC.md.
    `finops.Executive` names the four numbers roles.yaml's own
    executive-reporter owes (`allocation-coverage`, `unallocated-share` and
    `agent-attribution`, the only three of the twelve KPIs that vary with a
    period at all, plus `cost-per-outcome`, which never computes in this
    console until C7 and is therefore guaranteed to exercise the refusal on
    any estate) ONCE, so the packet `internal/deliver.executiveSection`
    builds and any future page reading the same figures cannot disagree
    about which four. `ExecutiveFigure.Numeric` is a real `float64` that
    defaults to Go's own zero value when the KPI has none -- deliberately,
    the same shape this file's own COALESCE history (invariants 24 and 25's
    own SUM bugs) has already been bitten by twice -- so a renderer that
    forgets to check `Blocked`/`HasVal` FIRST prints an honest, catchable
    "0.0" rather than nothing at all. The pack's second half is the last
    three posted deliverables -- any analyst's, any task's -- on the desk
    or desks whose total spend moved most between the reported period and
    the one before it (`estate.Totals` for each, ranked by the size of the
    move either way, `movedDesksSection`), filling across desks when the
    top mover has nothing posted on it yet rather than showing nothing.
    `internal/finops.applySideEffect` wires `explainer.publish` to
    `crew.PublishArtifact` (which itself finishes with a call to
    `crew.Publish`, the SAME state transition a person's stamp on a
    Commission-drafted explainer already goes through), reading the
    OPTION'S OWN ARTIFACT as the target this class was recorded-only for
    lack of, per invariant 27's own comment: the artifact's whole body,
    verbatim, is the explainer's body, and the option's summary is its
    topic. The explainer's Team and Audience are both the fixed string
    "leadership", which is not one of `world.Teams`'s ten roster names on
    purpose -- `internal/web`'s explainers page only links a row's team to
    `/team/{name}` when `isRealTeam` finds a real one there, and
    `?audience=leadership` is the leadership page C8-SPEC.md names: the
    same route, filtered to rows whose Audience matches.
    *(gate: `TestExecutiveReturnsFourFiguresWithPreviousValuesAndDeltas`,
    `TestExecutiveNeverGivesARefusedKPIAValue`,
    `TestExecutiveSaysNoPreviousPeriodForTheFirstPeriod` (`internal/finops`,
    `Executive` itself, the last one built by hand rather than with
    `estate.Seed`, which always spans several months, to reach the
    boundary at all) and `TestExecutiveSectionSaysNoPreviousPeriodForTheFirstPeriod`
    (`internal/deliver`, the same boundary at the RENDERED line: the first
    test alone only reached `HasPeriod`, the data-layer flag, and never
    called `Packet()`, so nothing checked that `executiveFigureLine` ever
    reaches the branch that prints the words the scenario names);
    `TestExecutiveSectionCarriesTheFourNumbers`,
    `TestExecutiveSectionIsAbsentForAPlainDeskReporter` (gated on
    "decision-framing", exec-reporter's own second skill, never
    "exec-reporting" alone, which the desk reporters already share and
    already answer to with `reportingSection`),
    `TestExecutiveSectionShowsARefusedKPIAsRefusedNeverZero`,
    `TestExecutiveSectionShowsTheLastExplanationOnTheDeskThatMovedMost`,
    `TestExecutiveSectionFallsThroughADeskWithNoPostedExplanation`,
    `TestExecutiveSectionTrimsAOneMegabyteExplanationBody` (`internal/deliver`,
    the section itself, its own assertions widened to require the
    explanation's title actually reached the packet and its body cut at
    exactly 200 bytes -- the original two checks alone held vacuously
    true on `main`, where the whole section does not exist, so neither
    caught its own absence); `TestApplyExplainerPublishPublishesTheArtifactsBodyAsAnExplainer`
    (`internal/finops`, the wiring, actor "supervisor" since explainer.publish
    is the supervisor's own `decides_alone` class);
    `TestTheLeadershipPageShowsTheExecutivePackOnlyAfterAStamp`,
    `TestTheLeadershipPacksTeamIsNotALinkToANonexistentTeamPage`,
    `TestAScriptTagInThePacksTitleRendersAsTextOnTheLeadershipPage`
    (`internal/web`, through the console's own read routes).
    `scripts/gates-have-teeth.sh`'s `the executive pack: show a refused KPI
    as zero` case plants the mutant C8-SPEC.md section 4 names by its own
    words, removing `executiveFigureLine`'s Blocked/HasVal guard whole so
    execution falls into the value branches with `Numeric` at its zero
    value. Two more mutants were planted by hand and reverted rather than
    kept as permanent cases: `crew.PublishArtifact` returning before
    calling `Publish`, caught by
    `TestApplyExplainerPublishPublishesTheArtifactsBodyAsAnExplainer`'s own
    state and publisher assertions (the row exists but stays a draft,
    publisher empty); and `executivePeriod` reading one month further back
    than the one actually beside `period`, caught by
    `TestExecutiveReturnsFourFiguresWithPreviousValuesAndDeltas`'s own
    cross-check against `Allocate` called on the EXACT expected previous
    month directly, which a merely internally-consistent delta
    (`Numeric-PrevNumeric`) would not have caught on its own.)*
37. **The owner of an anomaly's team is told the moment its explanation is
    posted, never before and never invented, and the queue measures how
    long that actually takes.** C1-SPEC.md. `@decided 2026-09-02`: replace
    the people in these roles more fully. The two ends of the desk a
    person did without thinking, until now: `crew.OwnerOfAnomaly` maps an
    anomaly to who to tell -- the team's own named owner in `teams` when it
    has one, and otherwise the analyst's own owner, read off `tasks.owner`
    of the task this anomaly opened, the same chain `finops.ownerOfOption`
    and `deliver.waitingOwner` already read for the identical question from
    an option's own side (B3), never re-derived from the roster the way
    invariant 6 already refuses to for spend; "unclaimed" when neither has
    one, with a reason either way, never an error a page has to remember to
    check. `teams` did not exist before this: `crew.EnsureTeamOwner` adds
    its `owner` column the way `EnsureArtifactProvenance` adds
    `artifacts.source`, called from `crew.Seed` beside it.

    `anomaly_explained` already existed on the wire
    (`internal/stack/types.go`); no new type is added. What is new is a
    SECOND call site: `internal/web.tellOwnerAnomalyExplained`, reached from
    `artifactAction("post")` only after `crew.Post` has already succeeded,
    carrying the owner, the named cause (the first `anomaly.explain`
    option's own summary, when the deliverable offers one), the option
    classes offered, and the artifact id. This is deliberately not the same
    moment `internal/anomaly`'s own `"anomaly_"+state` emit fires (when the
    anomaly's OWN state moves to Explained, on a later APPLY): one tells the
    owner a deliverable exists to look at, the other records the decision
    once somebody has made it, and B3's `Explain`/`Dismiss`/`Accept` and the
    detector are unchanged by this step, including their own emit.

    The closure KPI, `finops.AnomalyClosureDays`, reports the median days
    from `detected_at` to `closed_at` per desk over a month, on
    `anomaly.DaysBetween` -- the ONE basis it shares with the anomaly page's
    own "open for N days" / "closed after N days" line
    (`internal/web.daysText`), so a per-desk figure and a per-anomaly one
    can never silently disagree about what a day means. It refuses, by
    name, on a desk that has closed nothing in the window, the same shape
    every KPI in `KPIs()` (`internal/finops/kpi.go`) already refuses rather
    than inventing a number it has no evidence for; a row whose
    `detected_at` will not parse is excluded from the median rather than
    crashing the desk's whole figure, and the result says how many were and
    why. Not wired into `KPIs()` itself in this step: the parity diff this
    step owns is exactly the anomalies list and the anomaly page, and a new
    `/kpis` row would widen it; surfacing it there is named as a follow-up
    in the PR body.

    The anomalies list gained the owner column and a "told" mark, read from
    the journal the way `/cadence` reads `crew_ran`
    (`internal/web.toldAnomalies`): a generous tail, filtered to
    `anomaly_explained`, keyed by the anomaly id the event itself carries.
    *(gate: `TestOwnerOfAnomalyReturnsTheTeamsOwnerWhenSet`,
    `TestOwnerOfAnomalyFallsBackToTheAnalystsOwner`,
    `TestOwnerOfAnomalyIsUnclaimedWithNeitherOwner`,
    `TestOwnerOfAnomalyFallsBackWhenTheTeamRowHasNoOwner`,
    `TestOwnerOfAnomalyHandlesAQuoteInTheOwnersName`,
    `TestOwnerOfAnomalyWithNoTaskAtAllIsUnclaimed`,
    `TestOwnerOfAnomalyWithNoTeamAtAllFallsBackToTheAnalyst`,
    `TestOwnerOfAnomalyWithNoTeamAndNoTaskOwnerIsUnclaimed` (`internal/crew`);
    `TestDaysBetweenFloorsToWholeDays`,
    `TestDaysBetweenRefusesUnparseableOrNegative` (`internal/anomaly`);
    `TestAnomalyClosureDaysReportsTheMedianOfTwoClosedAnomalies`,
    `TestAnomalyClosureDaysRefusesADeskWithNoClosure`,
    `TestAnomalyClosureDaysIsZeroWhenClosedTheSameDay`,
    `TestAnomalyClosureDaysExcludesARowWhoseDetectedAtWontParse`,
    `TestAnomalyClosureDaysOnlyCountsClosuresWithinTheMonth`
    (`internal/finops`); `TestPostingAnAnomalyDeliverableTellsTheOwner`,
    `TestARefusedSecondPostTellsNobodyTwice`,
    `TestTellingTheOwnerNeverChangesTheAnomalysOwnState`,
    `TestTheQueuePageShowsTheOwnerAndWhetherItToldThem`,
    `TestTheAnomalyPageSaysHowLongItHasBeenOpen`,
    `TestTheAnomalyPageSaysHowLongItTookToClose`,
    `TestDirectExplainDoesNotFalselyMarkTheQueueTold` (`internal/web`).
    `scripts/gates-have-teeth.sh`'s `anomaly desk: emit before the post
    instead of after` case plants exactly that -- moving
    `tellOwnerAnomalyExplained` ahead of `crew.Post` so it fires
    unconditionally -- and requires `TestARefusedSecondPostTellsNobodyTwice`
    to catch it (@measured 2026-09-03: the mutation makes a refused second
    post journal a SECOND `anomaly_explained` for the same anomaly, red on
    "after a REFUSED second post: 2 anomaly_explained events, want still
    1"); the same case's edit to the existing `options: an analyst's Post
    applies an option` case moved its anchor onto this step's own
    `tellOwnerAnomalyExplained` call without changing what it proves.
    `scripts/gates-have-teeth.sh`'s `anomaly desk: told matches the event
    name alone, not its owner field` case plants a second, real bug found in
    review of this step's first version: `toldAnomalies` matched
    `Event=="anomaly_explained"` alone, which `internal/anomaly`'s own
    pre-existing, spec-unchanged `"anomaly_"+state` emit also fires on every
    Explain/Dismiss/Accept, including the pre-existing direct
    `POST /anomalies/{id}/explain` route -- which needs no task, team,
    deliverable or owner lookup at all, and never carries an `owner` field.
    A direct explain on an untagged, unassigned anomaly rendered
    Owner="unclaimed" and Told="told" on the same row at once; requiring the
    `owner` field non-empty, not the event name alone, fixes it.
    `TestDirectExplainDoesNotFalselyMarkTheQueueTold` (@measured 2026-09-03:
    dropping the field check reds on "the queue marks this anomaly \"told\"
    even though no owner was ever notified") is both the regression test and
    the gate's own subject. Two more mutants were planted by hand and
    reverted rather than kept as permanent cases, each caught by one of the
    tests above, the same shape invariants 27 and 31's own history already
    describes for this repository: computing the closed side of a day count
    from the moment of measurement (SQLite's `now`) instead of the stored
    `closed_at` (@measured 2026-09-03: red on "median days = 54, want 4
    (median of 2 and 6)" -- 54 being the real elapsed days to the moment the
    test ran, proving the mutation read the wrong clock rather than the
    stored fact) -- `@claude` 2026-09-03: this stands in for C1-SPEC.md
    section 4's own words, "compute closure from `updated` instead of
    `closed_at`"; no `updated` column exists anywhere on `anomalies` (only
    `detected_at` and `closed_at`, and nothing ever adds one), so that
    literal mutant cannot be planted on this schema, and this is a related
    but different fault (the wrong TIME SOURCE, not the wrong COLUMN) rather
    than the one the spec names; and dropping the reason from the owner
    lookup, returning `""` on every path (@measured 2026-09-03: red on "no
    reason was given for the owner lookup" and "reason \"\" does not say
    which team decided it").)*
38. **The optimizer's own packet ranks its recommendations by saving, never
    by the size string, and names the risk a short lookback carries.**
    C5-SPEC.md (numbered 33, not 32: B6B-SPEC.md's own invariant landed on
    `main` as 32 while this branch was in flight, after this branch's fork
    point -- see the PR body's "Invariant numbering collision" section).
    The providers already publish their own rightsizing and idle
    recommendations for free, and this step's whole surface is reading
    them: three readers (`aws-rightsizing`, Cost Explorer's own Rightsizing
    Recommendations CSV; `gcp-recommender`, a Recommender export;
    `azure-advisor`, Advisor's own cost recommendations CSV, which reports
    its saving as POTENTIAL ANNUAL cost and is divided by twelve, rounded
    half away from zero, the same convention `money.Parse` already uses)
    land in one shared `recommendations` table, and `deliver.recommendationsSection`
    reads it back for the optimizer families' own packet
    (`optimizer-aws/gcp/azure/onprem`, skill `rightsizing-analysis`). No
    model is called by this step and `infra.change` never enters the apply
    table, which invariant 23 already owns to nobody in the crew; this is
    read-only, all the way through.

    Ranked by `MonthlySavingCents`, descending, ties broken by resource so
    the same estate renders the same list every time (invariant 7) rather
    than on map or file order. A row's own lookback carries the sentence
    `roles.yaml`'s optimizer family already writes for itself in its own
    `owes` text ("a monthly job looks idle to a fourteen-day window")
    whenever that lookback is fourteen days or fewer, and stays silent
    about the risk otherwise. Top ten, with a trailing "and N more".

    The comparator itself is `connectors.RankBySaving`
    (`internal/connectors/rightsizing.go`), called by BOTH
    `deliver.recommendationsSection` and web's `/rightsizing` page, which
    wants the identical order ("a person reading this page and an analyst
    reading its packet see the same list in the same order"). It did not
    start that way: coordinator review of PR #34, 2026-09-03, found that
    the page carried its own separately-maintained copy of this same
    comparator, and that `scripts/gates-have-teeth.sh`'s "rank by current
    cost" case (below) only ever mutated the `internal/deliver` copy --
    proven by planting the identical mutation directly in the page's own
    copy by hand and running `go test ./internal/web/...`, which passed
    clean, since no test in that package checked row order at all, only
    substring presence. `@claude` 2026-09-03: two callers wanting the same
    order is not a reason for two copies of a comparator, so now there is
    one, `RankBySaving`, and one gate on it protects both callers by
    construction rather than by each being separately remembered.
    *(gate: `TestRankBySavingOrdersDescendingWithResourceTiebreak` in
    `internal/connectors`, `RankBySaving`'s own direct proof, isolated from
    any DB or HTTP surface; `TestRecommendationsSectionRanksBySavingFromAFixtureImport`,
    `TestRecommendationsSectionFlagsShortLookbackNotLong`,
    `TestRecommendationsSectionCapsAtTenWithAndNMore`,
    `TestRecommendationsSectionEmptyForADeskWithNoImports`,
    `TestPacketIncludesRecommendationsOnlyForRightsizingAnalysis` in
    `internal/deliver`; `TestAWSRightsizingIsRead`, `TestGCPRecommenderIsRead`,
    `TestAzureAdvisorIsRead`, `TestAzureAnnualToMonthlyRoundsHalfAwayFromZero`,
    `TestEmptyFileIsZeroRows`, `TestImportIsIdempotentForRightsizing`,
    `TestTestDescribesRightsizingWithoutWriting`,
    `TestRecommendationsFiltersByDesk` and `TestHostileRightsizingInput`
    (an unknown header set; a negative saving; a resource id and a field
    each carrying an embedded quote or comma; a UTF-8 BOM; CRLF line
    endings; a 100 MB line, memory measured before and after) in
    `internal/connectors`; `TestTheRightsizingPageReadsARealImport`,
    `TestTheRightsizingPageStartsWithNoneImported` and
    `TestTheRightsizingPageOrdersRowsBySavingNotBySize` (the row-order
    proof the page's own gap needed) in `internal/web`, the same
    end-to-end shape `TestTheAIPageReadsARealImport` already holds for
    `tokenfuse-focus`; `/rightsizing` is also now on
    `TestPagesRenderTheSameTwice`'s own curated path list
    (`internal/web/owners_test.go`), which it was missing from before.
    That a reader earns `Built` only by being registered is invariant 22's
    own gate, `TestBuiltMeansAReaderExists`, unchanged and already proving
    it for these three entries too, because `Status` is derived from the
    `readers` map in exactly the one place invariant 22 describes.
    `scripts/gates-have-teeth.sh` plants the mutant C5-SPEC.md names by its
    own words, "rank by current cost": the comparator inside
    `RankBySaving` swapped from comparing `MonthlySavingCents` to
    comparing `Current` (the resource's own size string, e.g.
    "m5.2xlarge") -- Go allows `>` on strings, so this still compiles, and
    the list silently reorders itself alphabetically by instance type
    instead of by money; caught now by all three of
    `TestRankBySavingOrdersDescendingWithResourceTiebreak`,
    `TestRecommendationsSectionCapsAtTenWithAndNMore` and
    `TestTheRightsizingPageOrdersRowsBySavingNotBySize` (each
    `@measured` 2026-09-03 by hand, PR report has the transcripts), any one
    of which going toothless should still be caught by the other two.)*
39. **A renewal calendar is read from what a vendor actually said, never
    guessed, and the negotiation it prepares for stays outside the console.**
    C6-SPEC.md. `saas-seats` in `internal/connectors` is this practice's
    second reader (after `tokenfuse-focus`): one documented CSV header
    (vendor, product, seats issued, seats active, the window "active" was
    measured over, the per-seat monthly price in cents, the renewal date,
    the term in months, the notice period in days), refusing a header it
    does not recognise -- an unknown column or a missing one -- by name, and
    a row it cannot make sense of the same way, never a file refused by
    silence. `internal/finops.Licences` reads the table back into
    `world.Licence`, the SAME type the generated fixture already uses (the
    AI desk's own `AIUnits`/`world.AIUnit` split is the precedent), so the
    SaaS page and the renewals packet do not need to know which source
    produced a row, only whether anything was imported at all: a generated
    licence never reaches this table, so "any rows" is the whole test.
    `internal/finops.RenewalsWithin` is the calendar question, the next
    ninety days from a given day (`world.ExpiringWithin`'s own boundary,
    restated here because that function reads `world.Commitments` and
    cannot be reused for a different slice), and
    `internal/deliver.renewalsSection` is what the SaaS portfolio manager
    and the renewals analyst are actually handed: every renewal in the
    window with its own notice deadline, issued against active, the waste
    sitting in idle seats, and the word "no benchmark" on every one of
    them, because no benchmark connector exists anywhere in this practice
    today and a number with no source behind it is exactly `roles.yaml`'s
    own `never`, "invent a number it was not given." The SaaS page
    (`internal/web/practice.go`'s `saas`) shows the imported figures when
    there are any and says so; otherwise it shows the generated fixture and
    says that instead, the same split the AI page already holds between
    `finops.AIUnits` and `world.AIUnits()`. `@decided 2026-09-02`: the
    agent cannot conduct a negotiation with a vendor itself --
    `vendor.negotiate` is owned by `nobody` in `roles.yaml`, the same as
    `purchase` and `infra.change`, so it never enters
    `internal/finops/apply.go`'s table and `crew.MayDecide` already refuses
    it for every link this practice has, owner included; nothing new was
    built for that half, because nothing needed to be.
    *(gate: `TestSaasSeatsIsRead`, `TestSaasSeatsReimportConverges`,
    `TestSaasSeatsWasteIsCentsExactNotFloatRounded` and
    `TestSaasSeatsHostileInput` (`internal/connectors`, the same shape
    `tokenfusefocus_test.go`'s own hostile suite already holds: a missing
    header column, an unknown one, a value that will not parse, a ragged
    row, a truncated gzip, one good row beside one bad one, plus this
    format's own two domain refusals -- active greater than issued, a term
    of zero months) prove the reader; `TestSaasSeatsIssuedEqualsActiveIsZeroWasteNotRefused`
    holds the boundary the hostile suite's own refusal could otherwise have
    swallowed by mistake. `TestLicencesEmptyOnAFreshInstallNotAnError`,
    `TestIdleSeatsAreCountedNotGuessed`, `TestIssuedEqualsActiveIsZeroWaste`,
    `TestRenewalsWithinNinetyDays`, `TestRenewalsWithinIncludesTheExactEdge`,
    `TestRenewalsWithinIncludesToday`, `TestRenewalsWithinAWindowOfZeroOnlyMatchesToday`,
    `TestNoticeDeadlineComputation` and `TestNoticeDeadlineAlreadyPassedIsComputedPlainly`
    (`internal/finops`) hold the computation, and
    `TestLicenceNoticeDeadlineIsRenewsMinusNoticeDays`,
    `TestLicenceNoticeDeadlineOfZeroDaysIsTheRenewalDateItself` and
    `TestLicenceNoticeDeadlineOnAnUnparseableRenewsIsEmpty` (`internal/world`)
    hold `Licence.NoticeDeadline` directly, in the package that owns it.
    `TestRenewalsSectionListsTheCalendarWithNoticeDeadlines`,
    `TestRenewalsSectionDoesNotFlagANoticeDeadlineStillAhead`,
    `TestRenewalsSectionSaysNoBenchmark`,
    `TestRenewalsSectionIsEmptyWithNothingImported`,
    `TestPacketCarriesTheRenewalsSectionForBothSaasRoles` and
    `TestPacketDoesNotCarryTheRenewalsSectionForAnUnrelatedRole`
    (`internal/deliver`) hold the packet section.
    `TestSaasPageSaysGeneratedWithNothingImported`,
    `TestSaasPageShowsImportedFiguresWhenLoaded` and
    `TestSaasPageGuardsTheTeamLinkOnAnImportedRow` (`internal/web`) hold the
    page. `TestRenewalNegotiationIsNeverDecidedInsideTheConsole`
    (`internal/crew`) holds the boundary directly, on `crew.MayDecide` and
    `crew.Escalates` -- this one test does not go red before this step the
    way every other test here does, because the property it names (an
    owner-`"nobody"` class is never decided by any link, the owner
    included) already held generically before C6 existed; named here so a
    reader of this invariant does not have to take that on faith rather
    than reading the test. `scripts/gates-have-teeth.sh` plants and catches
    three mutants, named in C6-SPEC.md section 4: idle-seat waste computed
    through a float64 dollars-and-back round trip instead of int64 cents
    throughout, the notice deadline line dropped from the calendar, and a
    benchmark figure invented where none exists.)*
40. **A data-quality finding that crosses a threshold can stop a desk's
    whole crew, and only a person starts it again.** C9-SPEC.md. Three
    measurements per source and desk, every day, cents-exact throughout:
    freshness since the last charge against `T.stale`
    (`internal/finops.DataQuality`), and the share of that source's own
    month with no team -- twice over, since this console's own vocabulary
    already holds two different questions under that heading. "Untagged" is
    `charges.team IS NULL`, exactly what `internal/finops/allocation.go`
    already calls the Shared pot; "unallocated" is the narrower share a
    rule still could not place once one ran (`Allocate`'s own
    `Unallocated`, the same figure the KPI page already names "Cost with no
    owner", now broken out per source in `Allocation.BySource` rather than
    only for the whole estate). Both are checked against `T.untagged`,
    because `roles.yaml`'s own `meaning` field for that threshold says
    "unallocated share above which data quality reports it" and names no
    second number for the other reading. Every crossing is an integer
    comparison over cents (`crossesShare`), never a float division that
    could cross the same boundary two different ways on two different rows.

    A crossed finding reaches the data-quality analyst's own packet section
    (`dataQualitySection`) and its deliverable ends in a `data.halt` option
    naming the desk and the reason -- `AllowsNoOptions` gains `data.halt`
    as a fourth exception alongside the three commentary/forecast classes,
    because this one is CONDITIONAL prose: most days nothing crosses and
    the report is the freshness-and-coverage figures alone, with no options
    block at all. Applying `data.halt` (`internal/finops/apply.go`,
    `MayDecide("supervisor", "data.halt")` already true from `roles.yaml`'s
    own `decides_alone` list, so `finops.Supervise` applies it the same
    pass it is posted in) suspends every ACTIVE analyst on the named desk
    through the existing suspension function, journaled as
    `agent_state_changed` exactly as a hand-suspension already is -- no new
    wire type. The desk it targets travels in the option's own `Needs`
    field, the one already meant to carry "what a person would have to do"
    for a class the generic option shape has no dedicated column for, the
    same gap this file's own header already names for
    `allocation.rule`/`budget.set`/`explainer.publish`.

    A small table, `desk_halts` (`crew.DeskHalt`), holds what no
    per-analyst row can: which desk, since when, and whose decision request
    a stale halt is carried to. A second `data.halt` on an already-halted
    desk is a no-op, deliberately -- neither the start day nor the reason
    moves, because `T.stale_days` counts from when the crew actually
    stopped, and a start date that reset on every re-report of the same
    open problem could never reach it. `crew.CadenceDue` -- the one
    function `-due` and the console's `/cadence` page and `Propose` all
    already share -- skips a halted desk and says so in `Why`, once per
    desk regardless of how many of its analysts are already suspended (the
    ordinary "state != active" rule silently drops every one of them with
    no explanation on its own). `finops.Supervise` carries a halt that has
    lasted past `T.stale_days` to its own owner, `roles.yaml`'s own
    `hands_to_owner_conditions` for the supervisor -- the second condition
    that list names, alongside "two analysts answered differently," and the
    same decision-request mechanism `contradictionRouting` already uses for
    that one. Lifting (`crew.LiftHalt`, the desk page's own POST route)
    returns exactly the analysts THIS halt suspended, never every analyst
    the desk happens to show suspended now, because a desk can carry one
    suspended for an older, unrelated reason (`migration-watch`, kept
    suspended on `aws` since its own migration finished) that a halt must
    not silently reactivate.
    *(gate: `TestASourceWithNoChargeForTStaleDaysIsReportedStale`,
    `TestASourceWithNoChargeAtAllIsStale`,
    `TestFreshnessIsMeasuredFromTheLastChargeNotFromToday`,
    `TestUntaggedShareAboveTUntaggedIsReported`,
    `TestUnallocatedShareAboveTUntaggedIsReported`,
    `TestASourceUnderBothThresholdsIsNotCrossed`,
    `TestDataQualityMeasuresEveryDesk`,
    `TestDataQualityRunsCleanlyAgainstTheSeededEstate`,
    `TestWholeNumberThresholdRefusesAMissingThreshold`,
    `TestWholeNumberThresholdParsesTStaleAndTUntagged` and
    `TestDaysBetweenIsZeroOnAnUnparseableDate` (`internal/finops`)
    for the measurement; `TestAllowsNoOptionsIsTrueForDataHaltOnly` and
    `TestADataQualityReportWithNoOptionsIsAccepted` (`internal/crew`) for
    the options exception; `TestApplyDataHaltSuspendsTheDesksAnalystsAndDueSkipsIt`,
    `TestApplyDataHaltRefusesWhenTheOptionNamesNoDesk` and
    `TestApplyDataHaltWithNoSummaryUsesAGeneratedReason` (`internal/finops`)
    for applying it; `TestApplyHaltSuspendsEveryActiveAnalystOnTheDeskWithTheReason`,
    `TestApplyHaltOnADeskWithNoAnalystsStillRecordsTheHalt`,
    `TestASecondHaltOnAHaltedDeskDoesNotDoubleSuspend`,
    `TestLiftHaltReturnsTheAnalystsToActiveWithTheReasonJournaled`,
    `TestLiftHaltRefusesWithNoReason`,
    `TestLiftHaltOnADeskNotHaltedIsRefused` and
    `TestHaltsListsEveryHaltedDesk` and
    `TestADeskNameWithAQuoteIsSuspendedAndReadBackUnmangled` (`internal/crew`,
    C9-SPEC.md section 4's other hostile case, a desk name carrying a single
    quote) for the halt itself;
    `TestCadenceDueSkipsAHaltedDeskAndSaysWhy` and
    `TestProposeSkipsAHaltedDeskThroughCadenceDue` (`internal/crew`) for
    the skip; `TestAHaltOlderThanTStaleDaysIsCarriedToTheOwnerBySupervise`
    and `TestAHaltYoungerThanTStaleDaysIsNotCarried` (`internal/finops`)
    for the carry; `TestPacketCarriesDataQualityForTheDataQualityRole` and
    `TestPacketOmitsDataQualityForAnUnrelatedRole` (`internal/deliver`) for
    the packet section; `TestLiftHaltReactivatesTheDesksAnalysts`,
    `TestLiftHaltRequiresAReason`,
    `TestADeskPageShowsTheHaltBannerOnlyWhenHalted` and
    `TestAViewerCannotLiftAHalt` (`internal/web`) for the console action.
    `scripts/gates-have-teeth.sh`'s `due: skip the -due check for a halted
    desk` case plants the mutant C9-SPEC.md section 4 names, on the exact
    branch `CadenceDue`'s own halted-desk check is; two more named mutants
    -- measuring freshness from today instead of the last charge, and
    lifting without a reason -- were planted by hand and reverted rather
    than kept as permanent cases, caught by
    `TestFreshnessIsMeasuredFromTheLastChargeNotFromToday` and
    `TestLiftHaltRefusesWithNoReason` respectively, the same shape
    invariants 27 and 31 already establish for this repository.)*
41. **A registered driver moves the projection by its own measured effect,
    not by being blended into the plain run rate, and a frozen forecast
    remembers which drivers it already knew about.** C3-SPEC.md.
    `finops.ProjectWithDrivers` excludes every calendar day any registered
    driver's own window covers (clipped to the month being projected) from
    the run-rate side of the arithmetic -- both the sum and the day count
    for a desk-wide (`"*"`) driver, only that driver's OWN service's own
    share of each day for a scoped one, leaving every other service on the
    same desk in the baseline where it belongs -- and gives each driver its
    own line instead: a one-time driver's window is one day, so this is
    that day's own measured total added once; a recurring driver's window
    can span many days, so its own per-day rate repeats across every one of
    them, "by its window" rather than by a periodicity this registry does
    not carry. `finops.Freeze` records this per-desk figure and basis; once
    an option carries its own summary (`internal/finops/apply.go`'s
    `forecast.freeze` case, via `finops.SetForecastBasis`), the
    forecaster's own written words replace the generated sentence as the
    recorded basis. `finops.Missed` and `finops.LargestMiss` read that
    basis back to name the drivers a freeze did not know about, ranked by
    the largest scored error, and the KPI grades the FROZEN figure only,
    never a live recomputation of it.

    The scope-awareness above was not the first version: excluding the
    whole desk-day for ANY driver regardless of scope was, and it was found
    by the parity gate against the seeded estate, not by any test, because
    every hand-built fixture this branch wrote until then happened not to
    give a service-scoped driver's OWN window any other service's charges
    to collide with. onprem's own registry carries N04 ("Month-end batch on
    the storage array"), a RECURRING driver scoped to "Storage array"
    alone whose window spans the whole 14.5-month estate; with the whole
    desk-day excluded, onprem's Batch cluster, Virtualisation and Network
    vanished from the projection for as long as that window covered the
    month, because the baseline saw nothing left to average and the
    driver's own line only ever measures its own scope. Forecast accuracy
    on the seeded `/kpis` page went from 11.7% average error to 98.9%, with
    a 436% single-desk miss, before the fix.
    *(gate: `TestProjectWithDriversAddsAOneTimeDriverOnceInsteadOfAveragingItAway`,
    `TestProjectWithDriversRepeatsARecurringDriverAcrossItsWindow`,
    `TestProjectWithDriversWithNoDriversEqualsTheNaiveRunRate`,
    `TestProjectWithDriversIgnoresADriverWhoseWindowEndsBeforeThePeriod`,
    `TestProjectWithDriversRefusesAMalformedDriverWindow`,
    `TestProjectWithDriversHandlesADriverEffectInTheBillionsOfCents`,
    `TestProjectWithDriversRoundsOnceMultiplyingBeforeDividing`,
    `TestProjectWithDriversExcludesOnlyItsOwnScopeFromTheBaseline`,
    `TestMissedNamesADriverAddedAfterTheBasisWasWritten`,
    `TestMissedIsEmptyWhenTheBasisAlreadyNamesTheDriver`,
    `TestLargestMissPicksTheWorstErrorAndNamesItsDriver`,
    `TestLargestMissGradesTheFrozenFigureNotALiveOne`,
    `TestLargestMissBreaksATiedErrorOnTheAbsoluteGap`,
    `TestWorseMissOrdersByErrorPctFirst`,
    `TestWorseMissBreaksATiedErrorOnTheAbsoluteGap`,
    `TestWorseMissBreaksATiedGapOnThePeriod`,
    `TestWorseMissBreaksAFullTieOnTheSource` (unexported, tested directly
    against hand-built values rather than through Forecasts' own SQL order,
    which happens to already agree with the later-period and lower-source
    tie-breaks and so cannot tell them apart from simply keeping whichever
    row a query returned first),
    `TestSetForecastBasisOverwritesEveryDesksRow`,
    `TestSetForecastBasisWithEmptyStringChangesNothing`,
    `TestKPIsForecastAccuracyNamesTheLargestMissesDriver`,
    `TestApplyForecastFreezeUsesTheOptionsSummaryAsTheBasis` in
    `internal/finops`; `TestForecastingSectionShowsDriverLines`,
    `TestForecastingSectionShowsTheMissWithItsMissedDriver`,
    `TestForecastingSectionShowsTheMissOfAClosedPeriodEvenWhenTheOpenOneIsAlsoFrozen`
    (the open month is frozen too, the normal case a real installation hits
    every month, and its own unscored freeze is not the same question as
    "the most recently CLOSED one" -- reusing one variable for both let the
    miss of a genuinely closed month disappear the moment the open month
    was frozen as well, found running the packet against the real seeded
    estate rather than by any test that existed before it),
    `TestForecastingSectionShowsAMissOfZero` in `internal/deliver`;
    `TestTheForecastPageNamesTheDriversThatMovedTheProjection` in
    `internal/web`. `scripts/gates-have-teeth.sh` plants and catches three
    mutants, named in C3-SPEC.md section 4: applying a recurring driver's
    effect once, un-extended across its own window, instead of repeating it;
    rounding a driver's own per-day rate to a whole cent before multiplying
    by its window instead of dividing once after; and grading the largest
    miss's own figure against a freshly recomputed live projection instead
    of the one that was actually frozen.)*
42. **A Purchase row is never usage, and a commitment's coverage and
    utilisation are read from the store, never generated, once any real
    commitment exists.** C4-SPEC.md. `@decided 2026-09-02`: replacing the
    people in these roles more fully is the ask; that the agent must not buy
    anything itself is the boundary this invariant holds for the one class that
    was always going to test it, `purchase`. The FOCUS reader
    (`internal/connectors/tokenfusefocus.go`) now routes `ChargeCategory`,
    when a file's header carries it, before ever calling `parseFocusRow`:
    a `Purchase` row's own `CommitmentDiscountId`, `CommitmentDiscountType`,
    `CommitmentDiscountStatus`, `CommitmentDiscountQuantity` and
    `CommitmentDiscountUnit` are kept in a new `commitments` table
    (`CommitmentSchema`, upserted by id) and the row never reaches
    `ai_calls` at all -- the routing IS the guarantee that a commitment's
    own price cannot inflate a desk's derived Usage charges, not a filter
    applied after the fact. A file with none of the six optional columns
    (`ChargeCategory` plus the five above) needs no separate presence
    check: `focusField` already returns `""` for a column absent from the
    header, and `""` never equals `"Purchase"`, so every row takes the
    unchanged `ai_calls` path.

    `internal/finops/commitments.go` reads that table: `Coverage` is
    committed spend over eligible spend per desk and month (`money.Pct` on
    two whole-cent integers, never a dollars-first, coarser-rounded
    intermediate); `CommitmentUtilisation` is used over committed per
    commitment, over 100% being a real, healthy reading rather than a
    fault; `ExpiringCommitments` is the 90-day calendar, inclusive of an
    expiry today; `BreakEvens` ranks every real commitment by its own
    monthly saving (largest first), an exact integer-cents ceiling
    division, `OK=false` naming a candidate that never breaks even rather
    than printing a negative or a divide-by-zero month count. `eligibleCents`
    is desk-aware: `world.ResourceKind`'s own compute/database/accelerator
    classification for a cloud desk, every usage charge for the ai desk --
    the desk this reader's own `deriveCharges` always writes to -- because
    an LLM API call is not a compute, database or accelerator RESOURCE the
    way a rightsizing candidate is, but a committed-spend agreement with a
    model provider can still cover it. `Commitments` is the adapter the
    SaaS page's own Commitments panel (`internal/web/practice.go`) reads
    instead of `world.Commitments` directly: real rows, mapped into
    `world.Commitment`'s own shape so the existing template and its sort
    comparators need no change, once any exist; the generated waterline
    otherwise -- the same "real data first" switch `finops.AIUnits` already
    gives the AI page over `world.AIUnits`. `internal/deliver/packet.go`'s
    new `commitmentsSection`, gated on `commitment-modelling` or
    `waterline-tracking` (the commitment analyst's own skills), carries
    coverage, utilisation, the calendar and break-even into the task
    packet, top ten candidates ranked by saving with an "and N more" line,
    omitted entirely -- not a header over nothing -- until a connector has
    written a real commitment.

    `purchase`'s owner is `"nobody"` in `roles.yaml` (unchanged by this
    step: the commitment-analyst family already named it under `hands_up`)
    and `crew.MayDecide` refuses it before an `Owner` field is even read,
    for every role including the literal `"owner"` link, so
    `internal/finops/apply.go`'s table has no case for it: applying a
    `purchase` option marks the STAMP applied (a person recorded a
    decision) and performs no side effect, the same "text only" shape
    `allocation.rule` and `budget.set` already have.
    *(gate: `TestCommitmentColumnsFillTheCommitmentsTable`,
    `TestAbsentCommitmentColumnsLeaveTheCommitmentsTableAlone`,
    `TestPurchaseRowsAreNeverCountedAsUsage`, `TestCommitmentBoundaries`
    (zero quantity accepted, an expiry today kept as today),
    `TestCommitmentHostileInputs` (a negative quantity refused, a status
    outside the FOCUS enumeration kept and flagged in the import summary, a
    1 MB id refused, a Purchase row with no id refused rather than falling
    through to `ai_calls`), `TestCommitmentCostIsNeverParsedThroughFloat64`
    in `internal/connectors`; `TestCoverageIsCommittedOverEligiblePerDeskAndMonth`,
    `TestCoverageOnACloudDeskCountsOnlyComputeDatabaseAndAccelerator`,
    `TestCoverageRefusesADeskWithNoEligibleSpend`,
    `TestCoverageDoesNotRoundThroughDollarsFirst`,
    `TestUtilisationIsUsedOverCommittedPerCommitment`,
    `TestUtilisationOfAZeroQuantityCommitmentDoesNotCrash`,
    `TestExpiryCalendarListsWithinNinetyDaysNotBeyond`,
    `TestBreakEvenMonthsForAKnownFixture`,
    `TestBreakEvenNeverForACommitmentThatCostsMoreThanOnDemand`,
    `TestCommitmentsFallsBackToTheGeneratedWaterline`,
    `TestCommitmentsReadsRealRowsOnceAnyExist`, `TestHasRealCommitmentsIsFalseOnAFreshStoreTrueOnceOneExists`,
    `TestAsOfDayIsTheLatestChargeDay` in `internal/finops`;
    `TestCommitmentsSectionAppears`, `TestCommitmentsSectionListsAnExpiryWithinNinetyDays`,
    `TestCommitmentsSectionCapsCandidatesAtTenWithAndNMore`,
    `TestCommitmentsSectionIsAbsentWithNoRealData`,
    `TestCommitmentsSectionIsSkippedForAnalystsWithoutTheSkill` in
    `internal/deliver`; `TestTheSaaSPageReadsARealCommitment` in
    `internal/web`, end to end through the actual HTTP surface, the same
    proof `TestTheAIPageReadsARealImport` already gives the AI page's own
    switch; `TestApplyingPurchaseHasNoSideEffect` in `internal/finops`,
    which also checks `crew.MayDecide` directly for `"owner"`,
    `"supervisor"` and `"commitments"`.
    `scripts/gates-have-teeth.sh` plants three mutants, named in
    C4-SPEC.md section 4: computing coverage by rounding both sides to the
    nearest whole dollar before dividing rather than `money.Pct`'s own
    direct cents ratio (invisible on round-hundred fixtures, which is why
    `TestCoverageDoesNotRoundThroughDollarsFirst` uses 333/1000 rather than
    reusing the coverage test's own 150000/200000); disabling the
    `ChargeCategory == "Purchase"` routing check, so a commitment's price
    reaches `ai_calls`; and giving `purchase` a real case in
    `applySideEffect` (a `driver.one-time`-shaped one, the cheapest real
    side effect that table already has an example of).)*

43. **A driver written from an option carries the window the option named,
    never the wall clock.** DRIVER-WINDOW-SPEC.md.
    `internal/detect.Driver.Covers` has no periodicity column anywhere -- the
    window IS the extent of the rhythm -- so a recurring driver applied from
    an option used to get a one-day window (`Start = End =` the day `Apply`
    happened to run) and behave, in every number the forecast and the
    detector produce, exactly like a one-time one while the word "recurring"
    stayed beside it. Found by the owner reading `internal/finops/apply.go`
    while C3 (costcrew#38) landed `ProjectWithDrivers` ("recurring ones
    repeat by their window").

    `driver.recurring` and `driver.one-time` alone, of every class an
    analyst's or the supervisor's own deliverable may name, carry a
    structured `target` (`{"start", "end"}`, `crew.Option.Target
    json.RawMessage`, the same nullable `artifact_options.target` column
    C2's own `allocation.rule` target uses, costcrew#31 --
    `crew.EnsureOptionTarget` migrates an installation from before either
    existed). `crew.ValidateAndSaveOptions` refuses the WHOLE deliverable's
    options, the same way an out-of-vocabulary class already does, when
    `driver.recurring`'s target is absent, malformed, or spans more than 366
    days end from start; `driver.one-time` needs one only when its own task
    carries no anomaly ("that day IS the driver, nothing to ask") -- and is
    refused for carrying one anyway when it does, so a model cannot silently
    attach JSON this console will never read. `internal/finops.applyDriver`
    reads the target when the anomaly does not supply the day instead; a
    `driver.recurring` option, or a `driver.one-time` one with neither an
    anomaly nor a target, that reaches `Apply` anyway (an option saved
    before this change, or a caller bypassing the save-time gate) writes no
    drivers row and `Apply` returns a descriptive error instead of a guess --
    the same "real error, no side effect" shape this function already held
    for a task with no desk to write against.

    *(gate: `TestApplyDriverRecurringWritesADriversRow`,
    `TestApplyDriverOneTimeOnAnAnomalyKeepsTheAnomalysDay`,
    `TestApplyDriverOneTimeOnAnAnomalyIgnoresAnyTarget`,
    `TestApplyDriverOneTimeWithNoAnomalyAndATargetWritesItsWindow` for
    `applyDriver`'s own window rules; `TestApplyDriverRecurringWithNoTargetWritesNoDriversRow`
    and `TestApplyDriverOneTimeWithNoAnomalyAndNoTargetWritesNoDriversRow`
    for the "no target reaches Apply, real error, no row" path;
    `TestApplyDriverRecurringWithAMalformedTargetReturnsADecodeError` and
    `TestApplyDriverRecurringWithAnEmptyTargetObjectReturnsAnError` for a
    target that reached `Apply` by bypassing the save-time gate but does not
    decode, or decodes with nothing in it (`internal/finops`);
    `TestDriverRecurringWithNoTargetIsRefused`,
    `TestDriverRecurringWithAValidTargetIsSaved`,
    `TestDriverOneTimeOnAnAnomalyTaskNeedsNoTarget`,
    `TestDriverOneTimeWithNoAnomalyAndNoTargetIsRefused`,
    `TestDriverOneTimeWithNoAnomalyAndAValidTargetIsSaved`,
    `TestDriverTargetBoundariesAreAccepted` (start equals end, exactly 366
    days, a window entirely in the past), `TestDriverTargetHostileInputs`
    (end before start, a five-year window, dates that do not parse, a
    target on driver.one-time when its own task already has an anomaly,
    start and end written as numbers rather than strings),
    `TestDriverTargetOversizeIsCaughtByTheWholeBlockCap` (the pre-existing
    64 KiB whole-block cap) and `TestDriverTargetOverTargetMaxBytesIsRefusedByItsOwnCap`
    (this gate's own smaller 4 KiB cap, between the two) for the save-time
    gate; `TestEnsureOptionTargetAddsTheColumn` for the migration
    (`internal/crew`); `TestPromptNamesTheDriverTargetShapeForASupervisor`,
    `TestPromptNamesTheDriverTargetShapeForAnInvestigator`,
    `TestPromptOmitsTheDriverTargetShapeForARoleWithNeitherDriverClass` for
    the prompt sentence (`internal/deliver`);
    `TestTheTaskPageShowsADriverOptionsWindow`,
    `TestTheTaskPageOmitsTheWindowRowForAnOptionWithNoTarget` and
    `TestTheTaskPageOmitsTheWindowRowForAMalformedTarget` for the task page
    (`internal/web`). `scripts/gates-have-teeth.sh`'s
    `driver-window: write Start = End = day ignoring the target` case
    plants exactly the fault DRIVER-WINDOW-SPEC.md section 4 names first:
    reverting `applyDriver` to `time.Now().UTC()` for both ends of the
    window regardless of what the option's own target says. Three more
    mutants that same section names were planted by hand and reverted
    rather than kept as permanent cases, the same shape invariant 27's own
    history already describes for this file: accepting a `driver.recurring`
    option with no target at save time, caught by
    `TestDriverRecurringWithNoTargetIsRefused`; dropping the 366-day bound,
    caught by `TestDriverTargetHostileInputs`'s "a five-year window" case;
    and taking today's date for a `driver.one-time` option on a task with
    no anomaly even when a target is present, caught by
    `TestApplyDriverOneTimeWithNoAnomalyAndATargetWritesItsWindow`.)*

44. **The number a person reads before setting `-ceiling` is the number a
    live run will actually reserve.** PRICE-DISPLAY-SPEC.md. Found running
    the first real live crew task on a real Anthropic account: the dry-run
    report (no `-live`) printed a worst case of $0.0385 for task 294; the
    live run's own pre-call reserve refused it, saying "this call could cost
    $0.2312" -- exactly `loopsFor("anthropic")` (6) times more. One
    `execute()` of a task on the anthropic or openrouter engine can make up
    to `loopsFor(e.Engine)` model calls through the tool-calling loop
    (`tools/run/loop.go`), each one reserved before the first round is ever
    sent (`execute()`'s own `reserve()` call, `tools/run/live.go`); every
    OTHER place a worst case was compared against a ceiling or a guard --
    `report()`'s own printed table and summary line, `price()`'s own
    per-task Verdict against the guard, `spend()`'s own whole-run preflight
    ("the worst case of the whole run is checked... before the first call",
    this file's own package comment, point 3) and `-due`'s own
    `dueWorstMicros` -- summed or compared the RAW, single-call
    `e.WorstMicros` instead, so a task or a whole run could read as fitting
    and then be refused for real once `reserve()` applied a multiplier
    nothing else had ever been checked against. Only `report()` and
    `price()`'s Verdict are named by the incident itself; `spend()`'s
    preflight and `-due`'s were found reading this file and due.go while
    fixing those two, the identical gap in two more places.

    `reservedWorstCase(e estimate) int64` (`tools/run/main.go`) is now the
    one function every one of those five call sites reads --
    `e.WorstMicros * loopsFor(e.Engine)`, the same arithmetic `reserve()`
    always did -- so none of them can diverge from `reserve()` again the way
    this pair just had. `internal/deliver.LoopsFor` and `MaxToolRounds`
    mirror `tools/run/loop.go`'s own `loopsFor`/`maxToolRounds` (which are
    now one-line wrappers of these two, the same "moved here, old name kept
    as a wrapper" shape every other shared formula in that file already
    uses), because `internal/deliver.EstimateWorstCase` -- the `/cadence`
    page's own preview -- cannot import `tools/run`'s "package main" to read
    the multiplier there directly, and a cadence-due task on a looping
    engine is run by `tools/run -due -live` through the identical
    `execute()` and tool loop an ordinary sprint task is, so its preview
    carried the same gap. `tools/bench` needed no change: a bench case never
    enters the tool-calling loop for any engine, on `-live` or off it --
    `scoreLive` (`tools/bench/gateway.go`) calls `internal/deliver.Call`
    exactly once per case, the same single-shot path `tools/run`'s own
    `call()` uses for an engine OUTSIDE the loop (Bedrock), never
    `tools/run/loop.go`'s `anthropicToolLoop` or `openRouterToolLoop` --
    confirmed by reading every call site under `tools/bench` rather than
    assumed.
    *(gate: `TestReportsWorstCaseIsWhatTheLiveRunWouldActuallyReserve`
    (`tools/run`, this incident replayed: report()'s own printed figure
    against the exact boundary `execute()`'s `reserve()` requires, found by
    probing `runBudget` directly rather than duplicating live.go's own
    arithmetic in the test);
    `TestPriceRefusesATaskTheMultipliedWorstCaseCannotAffordEvenWhenTheSingleCallCanAffordIt`
    and `TestReportAndPriceVerdictNeverDisagreeOnWhichFigureIsMultiplied`
    for `price()`'s own Verdict, the second isolating both directions of the
    "multiplier on one figure, not the other" mutant at an exact one-cent
    boundary;
    `TestSpendRefusesTheWholeRunBeforeTheFirstCallWhenTheMultipliedWorstExceedsTheCeiling`
    for `spend()`'s own preflight (a ceiling between the single-call and the
    multiplied sum must refuse `spend()` itself, not reach `execute()`'s
    `reserve()` only to fail there silently, which `spend()`'s own refusal
    handling prints and swallows into a nil return);
    `TestDueRefusesBeforeAnyCallWhenTheMultipliedWorstExceedsTheCeilingButNotTheSingleCallWorst`
    (`tools/run`, `due_test.go`) for `dueWorstMicros`, the same boundary
    `TestDueRunsWhenTheCeilingExactlyEqualsTheWorstCase` already sat at and
    never checked, by its own comment's admission;
    `TestEstimateWorstCaseReturnsTheReservedFigureNotOneCallsOwnBound` and
    `TestEstimateWorstCaseIsUnchangedForASingleCallEngine`
    (`internal/deliver`) for the `/cadence` preview, computed independently
    of `EstimateWorstCase`'s own internals so the test does not merely agree
    with itself; `TestReservedWorstCaseMultipliesOnlyTheLoopingEngines` for
    the boundary itself -- `openrouter` gets the same 6x as `anthropic`,
    `bedrock` and an unknown engine are exactly 1x, unchanged. Three named
    mutants, each planted by hand and reverted rather than kept as a
    permanent case (`scripts/gates-have-teeth.sh` carries the fourth,
    below): reverting `report()`'s own sum while leaving `reserve()`'s,
    caught by `TestReportsWorstCaseIsWhatTheLiveRunWouldActuallyReserve`;
    hardcoding the multiplier to a fixed 6 rather than reading
    `loopsFor(e.Engine)`, caught by
    `TestReservedWorstCaseMultipliesOnlyTheLoopingEngines`'s own bedrock and
    unknown-engine cases; and applying the multiplier to `price()`'s own
    Verdict while reverting `report()`'s total (or the reverse), caught by
    `TestPriceRefusesATaskTheMultipliedWorstCaseCannotAffordEvenWhenTheSingleCallCanAffordIt`
    and `TestReportAndPriceVerdictNeverDisagreeOnWhichFigureIsMultiplied`.
    `scripts/gates-have-teeth.sh`'s own
    `price display: report a task's worst case without the loop multiplier`
    case plants the same first mutant as a permanent case, expect word
    `fail`.)*

    costcrew#67 (2026-09-18) found the second gap in the same figure: the
    bound counted the prompt and the output cap and nothing else, while the
    two looping engines send the whole tool catalogue (`anthropicTools()` /
    `openAITools()`, `tools/run/tools.go`) as `tools` on every round but the
    last, billed as input tokens: 2874 input tokens were settled for a
    prompt the estimate had bounded at about 2833. `estimate.CatalogueTokens`
    (`deliver.ToolCatalogueTokens(engine)`: the byte length of the rendered
    array, one token per byte, 0 for an engine outside the loop) now enters
    `e.WorstMicros` beside `PromptTokens`, in `price()` and in
    `EstimateWorstCase` alike, so `reservedWorstCase` and the `/cadence`
    preview both cover what is actually sent; the bound counts the catalogue
    on the last round too, which sends none, one catalogue's worth of slack
    in the safe direction. The two figures are constants in
    `internal/deliver`, pinned both ways by
    `TestTheToolCatalogueBoundIsWhatTheRunnerActuallySends` (`tools/run`),
    because this package cannot render a catalogue that lives in "package
    main"; adding a tool turns that test red with the new figure in its
    message. What is still NOT bounded: the growth of the conversation from
    round to round (each round re-sends every prior message and every tool
    result, capped at `toolResultMaxBytes` each); the 6x loop multiplier is
    the only cover for it. *(gate, added:
    `TestTheWorstCaseCoversTheToolCatalogueTheLoopActuallySends` (`tools/run`,
    the bound against the real rendered catalogue, anthropic and openrouter,
    bedrock unchanged), `TestTheToolCatalogueBoundIsWhatTheRunnerActuallySends`,
    `TestEstimateWorstCaseCountsTheToolCatalogueForALoopingEngine`
    (`internal/deliver`); `scripts/gates-have-teeth.sh`'s `price display:
    the tool catalogue is dropped from the worst case` case.)*

45. **A role family's own reads promise is backed by a right the console
    actually grants.** `roles.yaml`'s `reads` line is rendered VERBATIM into
    every one of that family's analysts' prompts
    (`deliver.JobDescriptionBlock`'s "Reads: ..." line), so a family whose
    reads line promises something no skill's rights back is a promise the
    model will try to keep and be refused for. Found live, 2026-09-03
    (PARTNER-BUDGETS-RIGHT-SPEC.md): `partner-gcp` (skill
    `stakeholder-briefing`) tried the `budgets` tool because
    `finops-partner`'s own reads line says "the team's budgets," was refused
    twice (no `budgets-read`), and the task ended blocked with USD 0.1302
    spent and no deliverable -- the tool gate worked exactly as designed
    (invariant 26); the family's own mission and its rights had drifted
    apart. Fixed by adding the missing right to the one skill responsible in
    each of the four families this pass found a gap in, never by narrowing
    the reads text: `stakeholder-briefing` gains `budgets-read`
    (`finops-partner`, the reported defect); `allocation-rules` gains
    `export-data` (`chargeback-analyst`'s "allocation for the period ... the
    unallocated pots"); `decision-framing` gains `kpi-registry`
    (`executive-reporter`'s "the KPI library"); `peer-comparison` gains
    `kpi-registry` (`benchmarking-analyst`'s "the estate's KPIs"). Each of
    the four skills touched is used by exactly one family (checked before
    touching it), so no sibling family sharing a skill name gained a right
    its own reads line never asked for. Three families' reads lines stayed
    genuinely ambiguous after this reading and are marked NOT PROVEN rather
    than guessed: `governance-analyst`'s "budgets without a team" names no
    tool that reads budgets that way (neither the `budgets` nor the
    `variance` tool takes a "missing team" filter); `data-quality-analyst`'s
    "unallocated share" could equally be a SQL aggregate over `charges`
    (`sql-readonly`, already held) or the `allocation` tool's own figure
    (`export-data`, not held); `ai-spend-analyst`'s "ai_calls ... per agent,
    per model, per unit" names a table no tool in the catalogue reads at all
    (`charges_query` is scoped to `charges`, `drivers` and `attribution`
    only, invariant 26), which is a missing TOOL rather than a missing
    RIGHT and is out of this invariant's own scope.
    *(gate: `TestEveryFamilysReadsPromiseIsBackedByARight`
    (`internal/crew/reads_rights_test.go`), the concrete, mechanical version:
    a hand-reviewed mapping, `readsRequiresRights`, names for every family
    which of the five rights that gate a catalogue tool (`figures-read` is
    the unconditional floor and is never listed) its reads line's own words
    require, read once by hand rather than parsed from the prose
    mechanically; one sub-test per family the mapping names a requirement
    for, each independently red-first against the unfixed rights.
    `TestReadsRightsMappingCoversEveryFamily` holds the mapping's own key set
    against `roles.yaml`, both ways, so a role family added later and never
    hand-reviewed here fails loudly rather than silently passing nothing.
    `TestAStakeholderBriefingAnalystCallingBudgetsSucceeds` (`tools/run`)
    reproduces the live failure directly through `dispatch()`.
    `TestStakeholderBriefingGrantsExactlyItsThreeRights` holds the over-grant
    direction for the one skill this defect was found on: an equality check,
    so a mutant dropping `budgets-read` and a mutant adding a right nothing
    in `finops-partner`'s reads line asks for are both caught by the same
    test. `scripts/gates-have-teeth.sh` plants both mutants.)*

46. **A provider's suggested budget never becomes this console's own budget
    figure.** PARTNER-BUDGET-RECOMMENDATIONS-SPEC.md. `@decided 2026-09-03`:
    a budget figure can come from the user, or from what the cloud providers
    themselves propose. A finops-partner's own packet
    section (`internal/deliver/partnerbudget.go`) cites what AWS Budgets,
    GCP's Cost Recommender or Azure Advisor would suggest beside the team's
    real, finance-set budget, imported through three new connectors
    (`aws-budgets-recommended`, `gcp-cost-recommender-budget`,
    `azure-advisor-budget`, `internal/connectors/budgetrecommendations.go`)
    into a new table, `budget_recommendations` (provider, team, month,
    recommended_cents, source file, imported at). `estate.CurrentBudgets` and
    `connectors.BudgetRecommendations` are read SEPARATELY and joined in Go,
    in the packet section alone: a recommendation is never read by
    `estate.BudgetVsActual`, `crew.SpendInMonth`'s guard math, `headroomOf`,
    or any other headroom or guard computation anywhere in this codebase, and
    no code path anywhere copies a `budget_recommendations` row into
    `budgets`. The section shows both figures, the gap in cents and as a
    percentage, and the sentence naming which is which ("the team's own
    budget, set by finance" beside "what \<provider\> suggests, not applied
    anywhere"), gated on the `stakeholder-briefing` skill the same way
    `reportingSection` and `forecastingSection` gate on theirs -- every
    seeded `partner-<desk>` analyst carries exactly that skill and no other
    seeded analyst does. A team-month pairing missing either side is left
    out, never shown against an invented zero, and the whole section is
    absent when nothing pairs.
    *(gate: `TestCurrentBudgetsAndSpendInMonthSourceNeverMentionsBudgetRecommendations`
    (`internal/deliver`), a structural read of `CurrentBudgets`,
    `BudgetVsActual`, `SpendInMonth`, `CheckGuards` and `headroomOf`'s own
    source, refusing any mention of `budget_recommendations` inside their
    OWN FUNCTION BODIES rather than the whole file, so an innocent comment
    naming this feature elsewhere in the same file cannot trip it --
    invariant 1's own warning about a gate that fires on prose, applied here
    on purpose.
    `TestImportingABudgetRecommendationNeverChangesRealBudgetComputations`
    holds the same property behaviourally: `BudgetVsActual`, `CurrentBudgets`
    and `SpendInMonth` are `reflect.DeepEqual`, byte for byte, before and
    after a real import through `connectors.Import`.
    `TestPartnerBudgetSectionAbsentWhenOnlyTheRealBudgetExists`,
    `TestPartnerBudgetSectionAbsentWhenOnlyTheRecommendationExists` and
    `TestPartnerBudgetSectionIgnoresARecommendationForAMonthWithNoRealBudgetRow`
    hold "never shown as if it were paired";
    `TestPartnerBudgetSectionCitesBothFiguresWithTheGap` holds the "not
    applied anywhere" sentence and the gap itself;
    `TestPartnerBudgetSectionShowsAZeroGapWhenTheyMatchExactly` holds the
    zero-gap boundary, still shown, still labelled;
    `TestEndToEndAnImportedRecommendationReachesAPostedDeliverable` walks the
    whole path the second decision below asks for, import to a posted
    brief, `@claude`-authored fixture prose rather than a live model call.
    `scripts/gates-have-teeth.sh`'s own "guardrail: read
    budget_recommendations into CurrentBudgets result" case plants the
    spec's own named mutant -- `CurrentBudgets`'s query UNIONed with a
    select against `budget_recommendations` -- and requires the structural
    test to catch it. Two more mutants the spec names were planted by hand
    and reverted rather than kept as permanent cases: dropping the pairing
    guard's `continue` so a recommendation with no real budget is shown
    against a defaulted zero as if it were paired, caught by
    `TestPartnerBudgetSectionIgnoresARecommendationForAMonthWithNoRealBudgetRow`
    (NOT by `TestPartnerBudgetSectionAbsentWhenOnlyTheRecommendationExists`,
    which short-circuits earlier on `len(real)==0` and never reaches the
    mutated line -- found by actually running the mutation rather than
    assuming); and dropping the "not applied anywhere" sentence, caught by
    `TestPartnerBudgetSectionCitesBothFiguresWithTheGap`.)*

    `@decided 2026-09-03`, confirming the scope: everything discussed is to
    be done, tested, and built as a use case.
    `features/partner-budget-recommendations.feature` opens with both
    decisions.

47. **A refused KPI on the leadership page reads as a refusal, never as a
    zero, and the page carries no control.** C8-LEADERSHIP-SPEC.md
    (numbered 47, not 46: costcrew#45's own invariant landed on `main` as 46
    while this branch was in flight, after this branch's fork point). C8
    (costcrew#36, invariant 36) published the executive pack as an explainer
    whose Team and Audience are both the fixed string "leadership" and called
    `/explainers?audience=leadership` "the leadership page": nothing linked
    to it, the template still said "Explainers" with the team-facing intro
    and the Commission form, and the pack's own four numbers existed only as
    prose inside the body. `@decided 2026-09-03`, the ask this step serves:
    look again at CostCrew's own interface for anything new that could be
    added from what has been implemented. And C8's own `@decided
    2026-09-02`: replace the people in these roles more fully.

    A new GET route, `/leadership` (`internal/web/leadership.go`), its own
    template (`templates/leadership.html`), reuses `finops.Executive`,
    `crew.Explainers` and `renderBody` rather than copying any of them. No
    sidebar entry: `TestTheSidebarFitsAWindow` budgeted 27 links when this
    branch forked (a first attempt to add `/rightsizing` there went red on
    exactly that gate on 2026-09-03, invariant 19's own call to make, not
    mine); costcrew#48 later moved the budget to 28 with the owner's own
    decision (`@decided 2026-09-03`) to add `/rightsizing` specifically, and
    that decision does not
    extend to this page -- `/leadership` stays off the sidebar under the
    same rule invariant 19 already names, not because of which number the
    budget happens to be. Reached instead from two in-page links, always
    shown: `/kpis`'s own header ("The four figures a leader is owed each
    period, beside the pack written about them: Leadership") and
    `/explainers`'s own header ("Packs written for leadership are on their
    own page: Leadership"), the latter unconditional so the page is
    reachable on a fresh installation with nothing published yet.
    `?audience=leadership` on `/explainers` keeps working exactly as C8 left
    it, its own tests untouched.

    The page shows the four `ExecutiveFigure`s as real tiles, in
    `executiveKPIIDs` order, each one's own value slot holding
    `{{if .HasVal}}` the KPI's own `Value` and `Unit` `{{else}}` its
    `Blocked` sentence `{{end}}` -- the same Blocked-before-HasVal guard
    invariant 36 already holds for the packet's own `executiveFigureLine`,
    now at the page. `Value`, not a reformatted `Numeric`: found in review
    of this PR's own first version, which printed every figure through
    `printf "%.1f" .Numeric`, right for the three percentages
    (allocation-coverage, unallocated-share, agent-attribution) and wrong
    for cost-per-outcome, a small MONEY figure -- a real $0.02 collapsed to
    "0.0" through that verb, a real reading arriving through the VALUE
    branch and reading exactly like the refusal the OTHER branch already
    guards against. The KPI library already decided each figure's own
    precision (`fmt.Sprintf` for the percentages, `money.Micros.String`'s
    own two-or-four-decimal choice for cost-per-outcome); the page prints
    that string rather than reformatting the float. `Numeric` and
    `PrevNumeric` keep their own purpose unchanged -- the float the delta
    arithmetic and the `HasVal`/`PrevHasVal` guards need, Go's own zero
    value on a refusal exactly as invariant 36's own comment on
    `ExecutiveFigure` already explains -- and are simply never the thing
    printed any more. `PrevValue string`, new on `finops.ExecutiveFigure`
    (`internal/finops/kpi.go`), carries the previous period's own `Value`
    the identical way; set in `Executive()` in the SAME block that already
    sets `PrevNumeric` from it, so the two can never disagree about which
    period's string is which. The delta line is the one figure this
    template still formats itself, because it is COMPUTED
    (`Numeric - PrevNumeric`) rather than read off a KPI's own string -- the
    library never wrote a string for a difference of two of its own numbers
    -- and it prints with `%+.2f`, not `%+.1f`: a one-cent move on
    cost-per-outcome is a real change, and `%+.1f` would round it away to
    "+0.0", the identical fault from the other side (a real move collapsed,
    not a refusal skipped). The period line reads "Period P, beside PREV." or,
    on the estate's very first period, "Period P; no previous period." Below
    the tiles, one sentence names the tiles and the packs as two different
    questions (invariant 13, figures reconcile), so a leader who sees a tile
    disagree with an older pack is not misled. Published leadership packs
    only (`crew.Explainers` filtered to `Audience == "leadership" AND State
    == "published"`), newest published first (a stable sort on `Published`,
    which keeps `crew.Explainers`' own id-DESC order as the tiebreak for two
    packs published in the same second, rather than map or query order --
    invariant 7). **This page has no form, no CSRF field, no button**: a
    leader reads, and a viewer sees exactly what an operator sees.
    *(gate: `TestTheLeadershipPageShowsTheFourFiguresForTheLatestPeriod`
    (a real AI-attributed charge is planted inside the seeded estate's own
    existing period so agent-attribution joins allocation-coverage and
    unallocated-share as a real value, without adding a new month that
    would move which period `Executive()` reports on),
    `TestTheLeadershipPageShowsARefusedKPIAsRefusedNeverZero` (cost-per-outcome
    refuses on the seeded estate before any AI import; the assertion is
    scoped to that one tile's own markup, since a page-wide search for "0.0"
    would also match an ordinary number like "90.0"),
    `TestTheLeadershipPageShowsASmallCostPerOutcomeWithoutLosingItsDigits`
    (the `Value`/`PrevValue` regression itself: one `ai_calls` row per
    period, one outcome each, priced so `perOutcome` lands on an EXACT
    known figure -- $0.02 current, $0.03 previous -- proving `Value`,
    `PrevValue` and the delta all keep their own digits at once; the
    refusal test above cannot catch this, since its own fixture never
    reaches the `HasVal=true` branch at all),
    `TestTheLeadershipPageSaysNoPreviousPeriodForTheFirstPeriod`
    (`startSingleMonth`, the same four-schema, one-row shape
    `internal/finops/executive_test.go`'s own `estateSchemaOnlyDB` and
    `singleMonthDB` already build, reused at the web layer because
    `finops.KPIs()` -- which `Executive()` calls internally before filtering
    to its own four -- needs every one of those four schemas to run at all,
    not merely the ones the four executive figures touch),
    `TestTheLeadershipPageListsOnlyPublishedLeadershipPacks` (two published
    leadership packs stamped in REVERSE creation order -- the one created
    first is given the later `published` timestamp by a direct `UPDATE` --
    so a sort that silently used id or insertion order instead of
    `Published` would fail this the same way a correct one would),
    `TestTheLeadershipPageHasNoControlsEvenForAnOperator` (a published pack
    is planted FIRST, not an empty page: found by hand while planting this
    invariant's own gates-have-teeth.sh mutant, a control added inside the
    `{{range .Packs}}` block passed this test outright the first time, since
    the fixture it ran against had no packs for the loop to ever render),
    `TestAScriptTagInAPacksTopicRendersAsTextOnTheLeadershipPage`,
    `TestTheKPIsAndExplainersPagesLinkToTheLeadershipPage` (`internal/web`,
    all in `leadership_test.go`). `TestPagesRenderTheSameTwice`
    (`internal/web/owners_test.go`) gained `/leadership` on its own path
    list.
    `scripts/gates-have-teeth.sh`'s "leadership page: reformat a KPI value
    instead of printing its own string" case plants the regression this
    fix closes, reverting both the value and previous-value lines from
    `.Value`/`.PrevValue` back to `printf "%.1f" .Numeric`/`.PrevNumeric`
    -- `@measured` 2026-09-03, caught by
    `TestTheLeadershipPageShowsASmallCostPerOutcomeWithoutLosingItsDigits`,
    whose scoped tile shows `<div class="v">0.0 USD/outcome</div>` and
    `previous: 0.0 USD/outcome` in place of "0.02"/"0.03". This case
    replaced an earlier one, "show a refused KPI as zero" -- the original
    named mutant (print `Numeric` unconditionally, dropping the `HasVal`
    branch) has no `.Numeric` left in the value slot to target once the fix
    landed, and the property it stood for is now this one instead: not
    "never print the raw float without a guard" but "never reformat a
    figure the library already formatted."

    Three more mutants were planted by hand and reverted rather than kept
    as permanent cases: `leadership.go`'s pack filter dropping its
    `State != "published"` half, so a draft leadership pack is listed
    alongside the published ones, caught by
    `TestTheLeadershipPageListsOnlyPublishedLeadershipPacks`; a publish
    form added inside `leadership.html`'s own `{{range .Packs}}` block,
    caught by `TestTheLeadershipPageHasNoControlsEvenForAnOperator` only
    after that test was strengthened to plant a pack first (its own comment
    says why); and the delta line alone reverted to `%+.1f`, leaving
    `.Value`/`.PrevValue` fixed, caught by
    `TestTheLeadershipPageShowsASmallCostPerOutcomeWithoutLosingItsDigits`'s
    own delta assertion, `change: -0.0 USD/outcome` in place of "-0.01".)*

48. **A document this repository names is a document a reader can reach.**
    CLAUDE.md cites 21 distinct `*-SPEC.md` files by bare filename, and until
    2026-09-03 not one of them was in any repository: they sat in a directory
    on their author's own machine, so for every other reader those citations
    led nowhere. Nothing caught it, because a filename in prose is not a link
    and no gate had ever read prose. Two kinds of name pass now: one that
    resolves to a file in this tree, and a `*-SPEC.md`, which is exempt from
    being HERE because those documents live in
    `TAIPANBOX/go-to-market-2026-09` and are private, as this file's own
    header section says. A third kind, a name that is neither, is a document
    renamed, moved or deleted while the sentence pointing at it stayed
    behind, and that is what this refuses. The gate deliberately does not
    check that the document says what the sentence claims, which nothing
    mechanical can. A URL is not a name this repository owes: a link into
    another repository is that repository's business, whether it stands bare
    or as the destination of a Markdown link whose text reads like a filename,
    and it is blanked out before the matcher runs. That was the gate's stated
    intent from the start and not its behaviour until 2026-09-18: the matcher
    read raw bytes, a URL's own path ends in `.md` and satisfies its character
    class, and the first README that linked straight to a public record in
    another repository was refused as a dangling document and had to be
    reworded to link to the repository instead of the file.
    *(gate: `TestEveryDocumentThisRepositoryNamesCanBeFound`, over CLAUDE.md
    and README.md, and `TestTheSpecificationsAreGivenAnAddress`, which holds
    the header section itself so the exemption cannot outlive the explanation
    a reader is sent to;
    `TestALinkToAnotherRepositorysDocumentIsNotThisGatesBusiness` holds the
    URL rule on one piece of prose carrying every shape at once, red first on
    the raw-bytes matcher with the URL tails named verbatim. Go comments are
    not scanned on purpose: they cite the same specifications several hundred
    times over and would report a filename where the stale thing is a
    sentence.
    `scripts/gates-have-teeth.sh`'s `documents: a full URL to another
    repository, bare and as a link` case requires the gate to pass on both
    URL shapes planted into a real citation, and `documents: a dangling bare
    name right after a URL is still caught` requires the blanking to stop at
    the URL and never swallow the sentence beside it. Its `documents: a named
    document that is neither in the tree nor a specification` case plants the
    fault that actually happened, in miniature: one letter added to
    `docs/stack-connection.md` in this file's own first paragraph, so a real
    citation becomes a name nobody can open. @measured 2026-09-03, both tests
    run red against their own faults before this gate existed: the first on a
    planted citation of a Markdown file that is not in the tree, the second on
    the header section renamed away. That first fault is also the one this
    gate caught in its own author's prose within a minute of existing: an
    earlier draft of this very paragraph NAMED the planted file, and naming it
    is enough to fail, since the gate reads prose and cannot tell a citation
    from an example. Hence the wording here, and hence the harness case
    mutating a real citation rather than adding a fictional one.)*

49. **A cookie is marked Secure when it actually needs to be, not only when
    this process happens to see the TLS handshake itself.** `setSession`
    read `Secure: r.TLS != nil`, and `-addr`'s own help text has always said
    to put a proxy in front for TLS. In that documented shape this process
    only ever sees plain HTTP on loopback: `r.TLS` is nil on every request it
    handles, even though the browser's own connection to the proxy is HTTPS
    end to end, so the session cookie was never Secure in the deployment
    this binary recommends. `-behind-tls` (and its environment twin,
    `COSTCREW_BEHIND_TLS`, backing its default the same way `-gateway` falls
    back to `COSTCREW_GATEWAY`) is the operator's explicit statement that
    such a proxy is there; it does not read `X-Forwarded-Proto` or any other
    caller-controlled header, because a header a stranger can set is not
    something a Secure decision should trust unless something else is known
    to strip it first, and nothing here does. Every cookie this server
    issues now goes through one helper, `Server.setCookie`, so the decision
    is made in exactly one place: `c.Secure = s.behindTLS || r.TLS != nil`.
    Off by default, which keeps today's behaviour unchanged. An operator who
    sets the flag and is still reached over plain HTTP directly (no proxy, or
    a browser pointed straight at `-addr`) is told so on the same "set" log
    line: a browser drops a Secure cookie from a non-localhost `http://`
    origin, so login would answer 303 to itself forever with nothing in the
    log or the page explaining why (Fable review, finding 1).
    *(gate: `TestLoginOverPlainHTTPIsSecureWhenBehindTLS` (the flag reaches
    the session cookie over plain HTTP),
    `TestLoginOverPlainHTTPStaysInsecureWithoutBehindTLS` (the negative
    control: unset, nothing changes),
    `TestEveryCookieCarriesSecureUnderTheFlag` (every cookie the server
    sets over signup, login and logout, not only the session one),
    `TestLoginOverRealTLSIsSecureWithoutTheFlag` (a real `httptest.NewTLSServer`
    handshake marks the cookie Secure through `r.TLS != nil` alone, the half
    of the OR no other test here exercises, since every other case talks
    plain HTTP where `r.TLS` is nil regardless of the flag -- added after
    Fable review found a mutant dropping this half, `c.Secure = s.behindTLS`,
    passed the first three tests outright, finding 3), and
    `TestEveryCookieGoesThroughOneSecurePosture`, which walks `internal/web`'s
    own non-test source with `go/ast` and requires exactly one occurrence of
    the bare identifier `SetCookie` and zero of the literal `"Set-Cookie"`.
    This is a TEST asserting today's source holds that shape, not a
    compiler-enforced guarantee: Fable review found the original version, a
    plain count of the literal `http.SetCookie(`, defeated by
    `w.Header().Add("Set-Cookie", ...)` (an entirely different literal) and
    by `sc := http.SetCookie; sc(w, c)` (no `(` immediately after the text it
    counted) -- both measured passing the old test outright, finding 2 -- and
    a determined enough rewrite (string concatenation building the header
    name at runtime, for one) could still defeat this version the same way;
    it catches the mutations a reasonable accident produces, not every
    mutation a search for one could construct.
    `TestBehindTLSLogNamesThePlainHTTPCookieDrop` (`cmd/costcrew`) holds the
    log sentence above. `scripts/gates-have-teeth.sh`'s
    `behind-tls: drop the flag from the cookie's own Secure decision`,
    `behind-tls: drop r.TLS from the cookie's own Secure decision` and
    `behind-tls: a stray Set-Cookie header outside setCookie` cases plant the
    three regressions this invariant exists to prevent, the last one planted
    in `cadencePage` specifically -- not signup, login or logout, the three
    routes `TestEveryCookieCarriesSecureUnderTheFlag` already enumerates --
    to prove the source walk catches a stray cookie anywhere in the package.)*

50. **Every wire type this console declares is emitted with a severity the
    shared envelope accepts.** agent-passport SPEC 6.1's `severity` is a
    closed enum (info, low, medium, high, critical); `stack.Emitter.Emit`
    refuses a value outside it, and the hash chain (`store.AsRecorder`)
    writes whatever it is handed, an empty value included. Two call sites
    were outside the enum at v0.2.0: the FOCUS reader journaled
    `generated_estate_replaced` with `""`, and `crew.journalOptionRefused`
    journaled `option_refused` with `"warn"`. The first was found on the
    appliance proving run of 2026-09-17 (costcrew#66): on a console teed
    onto the bus (`cmd/costcrew/main.go`, `store.Tee(st.AsRecorder(), em)`)
    the emit failed inside the reader's own transaction, the reader returned
    the refusal, the deferred rollback undid the whole import, and a real
    FOCUS export could not land on the board while the reader's own `/test`
    had read it fine (277 rows, 4 agents). Every test had handed that reader
    the chain alone, a fixture too convenient for the defect to exist in.
    The second reaches only the chain today (`tools/run` hands
    `ValidateAndSaveOptions` its `b.rec`, never the bus) and was found by
    the gate below on its first run. `generated_estate_replaced` now goes
    out as `info` (a fixture retired because real rows arrived is
    information, not a warning) and `option_refused` as `low` (the move
    `guard.go` already made for "warning": one level above info, since
    nothing was spent and nothing was changed).
    *(gate: `TestEveryWireTypeIsEmittedWithASeverityTheEnvelopeAccepts`
    (`internal/stack/severities_test.go`), a `go/ast` walk over every
    non-test file under `internal/`, `tools/` and `cmd/`: each `Emit` call
    site's kind and severity are resolved from the source (a literal, a
    local variable's assignments, a helper's parameter through its callers,
    a package-level function's own returns, a typed constant set) and every
    (kind, severity) pair is handed to a real `Emitter`; a refused pair, a
    declared wire type no site reached, and a shape the walk cannot resolve
    each fail by name rather than being skipped. It is a reading of today's
    source, the same limit invariant 49 states for its own walk, not a
    compiler-enforced guarantee.
    `TestReplacingTheGeneratedEstateIsJournaledWithASeverityTheBusAccepts`
    (`internal/connectors`) runs the replacement through the production tee
    and requires the import committed and the bus line `info`, credited to
    the operator; `TestReplacingTheGeneratedEstateLandsWhenTheConsoleIsOnTheBus`
    (`internal/web`, through `startOnTheBus`, the first harness in that
    suite whose recorder is the tee) replays the appliance's own POST and
    requires the redirect clean, the generated rows gone and the real ones
    present. All three were red on the unfixed code, the walk naming both
    sites at once. `scripts/gates-have-teeth.sh` plants both faults exactly
    as they were and requires the walk to catch each by name, and holds the
    walk to the enum rather than to one literal: moving `info` to `low` at
    the same site is a `pass` case, so a gate that merely pinned the word
    `info` would be reported OVEREAGER.)*

51. **The charge a run records is the gateway's own settlement of each
    call, and the estimate is only ever the reservation.** costcrew#67.
    Found on the appliance proving run of 2026-09-17: `costcrew-run -live
    -only 294` priced the task's worst case at 0.0115, the gateway settled
    the one real `claude-sonnet-5` call at 0.05811 (`GET /v1/runs` on the
    crew gateway, the Cloud's `/v1/units` agreeing), and the runner printed
    `Spent 0.0116 of a 0.15 ceiling` and booked that figure to the board.
    Nothing here had ever read a response header: `run.total()`,
    `tasks.live_micros`, the `tool_call` event's `cost_micros` and the
    supervisor's `plan_asks` row all carried `deliver.ActualMicros`, the
    provider's token counts at THIS repository's own price table, which is
    an estimate of a bill and not the bill. The gateway answers every
    metered 2xx with three headers (tokenfuse `crates/gateway/src/proxy.rs`;
    the names are frozen in that repository's compatibility contract):
    `x-fuse-cost-usd`, THIS call's settled cost; `x-fuse-spent-usd`, the
    RUN's cumulative spend as its ledger sees it; `x-fuse-price`, `known` or
    `fallback`. `deliver.ParseSettlement` (`internal/deliver/settlement.go`)
    reads them into `deliver.Settlement`, carried on every `Result` and on
    every tool-loop round and folded per task by `AddRound` (a task is
    settled only when EVERY round of it was), and `deliver.Charge` is the
    one function every recording site reads: the settlement when the call
    was settled, the caller's own priced figure otherwise. `@decided
    2026-09-18`: the per-call charge is `x-fuse-cost-usd`, never
    `x-fuse-spent-usd`: this runner shares ONE run id across every task of
    an invocation (`bus.run`) and runs four at once (`atOnce`), so the
    cumulative header would book task N with every earlier task's calls,
    the overstatement invariant 18 exists to prevent; the cumulative figure
    is read only for the summary line, as the largest value seen. The 5x
    itself is the gateway's fallback price for a model its book does not
    list (tokenfuse#305, that repository's fix): this console records the
    settlement, names `x-fuse-price: fallback` on the console line when it
    sees it, and does not correct the price. Money never passes through
    float64 (invariant 25): a header value goes through `money.ParseMicros`
    behind a stricter shape check (digits and one dot only, at most 32
    bytes, at most 1,000,000 USD), and a value that is missing, empty,
    duplicated, signed, non-numeric, negative or absurd is ABSENT, never a
    charge and never a panic; the runner then prices the call itself and
    the line says `priced by the runner: no settlement header`. The
    reservation stays the estimate (invariant 44); `settle` books the
    settlement even above what was reserved, so the next `reserve` is
    checked against what was actually spent and the ceiling holds forward.

    Where it says nothing: it does not re-price the reservation at the
    gateway's rate, so up to `atOnce` tasks already in flight can together
    overshoot the ceiling by their settlements minus their reservations
    (the gateway's own `x-fuse-budget-usd` bound is what holds that, at its
    prices); it does not say what the charge is when a 200 fails to parse
    (nothing is saved and nothing is booked, as before, though the gateway
    billed it); it covers OpenRouter only through a gateway that fronts the
    OpenAI wire (invariant 54, `-gateway-openai`) and never Bedrock, which
    has no route and is refused while any gateway is configured, so a call
    with NO gateway at all, direct, is still always priced by the runner; it
    does not cover `tools/bench`,
    whose live score still prints the runner's own price and writes nothing
    (invariant 29); and it does not fix the price book (tokenfuse#305).
    *(gate: `TestTheChargeRecordedIsTheGatewaysSettlement` (`tools/run`, the
    incident replayed: the issue's own 2874/200 call settled at 0.058110
    against the runner's 3/15, `tasks.live_micros`, `run.total()`, the
    console line and the bus event all reading 58110);
    `TestTheSummaryLineReadsTheSettledTotalAndTheGatewaysOwnRunTotal`;
    `TestFourTasksUnderOneRunIdAreNotOverCountedByTheCumulativeHeader` (four
    tasks at once, a cumulative header, each charged 5310 and the board 3
    cents, not 4 per-call and not 6 cumulative);
    `TestAHostileSettlementFallsBackToTheRunnersOwnPriceAndSaysSo`;
    `TestWithNoGatewayTheChargeIsTheRunnersOwnPriceAndTheLineSaysSo` (the
    negative control: a direct call is unchanged);
    `TestASettlementAboveTheReservationStillCountsAgainstTheCeiling`;
    `TestParseSettlementReadsTheGatewaysOwnThreeHeaders`,
    `TestHostileSettlementHeadersNeverPanicAndNeverBecomeACharge` (the
    parser over fourteen hostile shapes, a megabyte included),
    `TestCallAnthropicCarriesTheGatewaysSettlementOnItsResult`,
    `TestAddRoundSettlesATaskOnlyWhenEveryRoundWas`,
    `TestChargeIsTheSettlementWhenSettledAndTheCallersOwnPriceOtherwise`
    (`internal/deliver`);
    `TestAskPlanRecordsTheGatewaysSettlementNotItsOwnPrice` (`internal/web`).
    @measured `go test ./tools/run -run
    'TestTheWorstCaseCoversTheToolCatalogue|TestTheChargeRecorded|TestTheSummaryLine|TestFourTasksUnderOneRunId|TestAHostileSettlement|TestWithNoGatewayTheCharge|TestASettlementAboveTheReservation'
    -count=1` and `go test ./internal/web -run
    TestAskPlanRecordsTheGatewaysSettlement -count=1` 2026-09-18, against
    `cb90412` before this file's own product code existed: `the worst case
    0.0381 does not cover the 4190-byte tool catalogue the loop sends on
    every round: want 0.0506`; `tasks.live_micros = 11622, want 58110: the
    gateway settled the call at 0.05811 and the runner reported its own
    estimate as the charge`; the summary line printed `Spent 0.0116 of a
    0.15 ceiling.` where the fixed line names the settlement and the
    gateway's own run total; `task 1 recorded 15 micros; the gateway
    settled its own call at 5310 ...` and `the board carries 1 cents for a
    run that cost 0.021240, want 3`; every hostile-header subtest printed
    `cost 0.0000  (worst 0.0010)`, missing the `priced by the runner: no
    settlement header` words the fixed line carries; the no-gateway control
    printed the same missing words; `the second task was let through (2
    calls, err <nil>)`; and `plan_asks recorded 420 micros and 1 cents; the
    gateway settled the ask at 0.058110 (58110 micros, 6 cents) and the
    console booked its own estimate`. D1 to D6, R1 and the two amended
    `internal/deliver` estimate tests are red by compile at that same base
    (`undefined: ParseSettlement`, `undefined: deliver.ToolCatalogueTokens`,
    and their neighbours), the weaker form section 5 of the spec names for
    an API the change itself adds.
    `scripts/gates-have-teeth.sh` plants the header ignored, the cumulative
    header read per task, an absurd value accepted and a settlement rounded
    to cents per call, each as a `fail` case, and a widened byte cap as the
    `pass` case, so the hostile gate is held to the property and not to the
    literal 32.)*

52. **A release has both SBOM files before it attests and publishes them.**
    The v0.2.1 image was built and signed, but the release page stopped when
    the SPDX action could not open `dist/sbom.spdx.json`: its parent directory
    did not exist. The release workflow creates `dist` before either SBOM
    action. A pull request changing that workflow or the shared SBOM action
    runs the same action as the tag job and checks that the resulting SPDX and
    CycloneDX JSON files contain package inventories. Publishing jobs only run
    for version tags, including manual re-dispatches. *(gate: `.github/workflows/release.yml` job
    `release-sbom-check`; tag run of job `release page` proves attestation and
    publication, which the pull request cannot exercise.)*

53. **The supervisor selects among the analysts' own options inside
    `T.anomaly`; the owner is asked for key decisions and for what reaches
    people, not for every option an analyst offers.** `@decided 2026-10-04`,
    applying the rule recorded for invariant 27 on 2026-09-02: the owner is
    asked rarely. `roles.yaml` lists `option.select` in the supervisor's
    `decides_alone` and says what it covers, "option.select for options
    inside the analysts' own classes". `finops.Supervise` used to ask
    `crew.MayDecide("supervisor", class)`, which for that literal role only
    checks that the class's `owner` field is `supervisor`, so every option in
    a class the ANALYST link owns (`recommendation.rightsizing`,
    `anomaly.dismiss`, `anomaly.explain`, `driver.one-time`, and the rest)
    was carried to the owner as a decision request whatever its figure, and
    the supervisor's `option.select` was a sentence nothing read. Now
    `crew.SupervisorMaySelect(class)` answers, from `roles.yaml` alone: a
    class the supervisor owns is its own (`MayDecide`'s answer, unchanged);
    an analyst-owned class is selectable only while the supervisor's
    `decides_alone` lists `option.select` (read through `RoleFor`, so taking
    the entry out of the yaml makes the supervisor carry again); a class the
    owner holds, or that nobody in the crew decides (`purchase`,
    `infra.change`, `vendor.negotiate`), is never selectable.
    `crew.MayDecide`'s own meaning for the literal `supervisor` is unchanged
    for every other caller. The gate that already applied to the supervisor's
    own classes applies the same way: a figure above `T.anomaly` is carried,
    exactly at it is inside. A selected option is applied through the same
    `Apply` with `decided_by` `supervisor`, and its alternatives in the same
    deliverable are `not_chosen`, as ever. Two cases keep an analyst-class
    option with the owner even inside the threshold, both "two analysts
    answered the same anomaly": a contradiction (`contradictionRouting`
    decided the whole question goes to one owner, and the ranking must not
    settle it), and an anomaly an earlier option of the same pass already
    moved (a second transition on a closed anomaly is refused by the
    anomaly's own state machine and would abort the pass half way, so it is
    carried instead). That second guard is a choice this change made, not
    one the rule spelled out: two agreeing analysts on one anomaly now give
    one applied and one carried option, where the old pass carried both.
    Two older tests asserted the carrying itself and were the defect:
    `TestAgreeingOptionsOnTheSameAnomalyAreNotLinked` carried two agreeing
    explanations "because anomaly.explain is not in the supervisor's
    decides_alone list", and `TestOptionsWithinOneDeliverableNeverContradict`
    carried two alternatives of one deliverable at a small figure for the same
    reason; both keep their real property (agreeing or alternative options
    are never read as a disagreement) and no longer assert the carrying.
    *(gate: `TestTheSupervisorSelectsAnAnalystClassOptionWithinTAnomaly`,
    `TestTheSupervisorsSelectionOfAnAnalystClassCarriesItsSideEffect`,
    `TestAnAnalystClassOptionOverTAnomalyIsCarried`,
    `TestAnAnalystClassOptionExactlyAtTAnomalyIsApplied`,
    `TestOwnerAndNobodyClassOptionsStayCarriedWithinTAnomaly`,
    `TestSelectingAnAnalystOptionResolvesItsHandsUpAlternative`,
    `TestAContradictedAnalystOptionIsStillCarriedToTheOwner`,
    `TestASecondOptionOnAnAnomalyTheSupervisorAlreadyDecidedIsCarried`,
    `TestSupervisorMaySelectReadsOptionSelectFromTheJobDescription`,
    `TestMayDecideForTheSupervisorStillOnlyChecksTheClassOwner`, seven
    `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*
54. **A live model call goes through the gateway that fronts its engine's
    wire, or is refused. With any gateway configured it is never sent direct.**
    `@decided 2026-10-04`: the silent ignore of a configured gateway is
    removed, and the explicit setting that replaces it is a second flag.
    `deliver.Call` routed `openrouter` and `bedrock` to their own hosts and
    ignored its `Gateway` argument whatever `-gateway` said, on the ground
    its own comment gave, that TokenFuse speaks nothing OpenAI-shaped. That
    ground went on 2026-09-07: TokenFuse serves `POST /v1/chat/completions`
    through a second front door (the OpenAI-door design note in the
    tokenfuse repository), and
    ONE gateway process forwards ONE upstream wire shape, chosen by its own
    `TOKENFUSE_WIRE`, so an OpenRouter-shaped gateway is a separate process
    and a separate URL from an Anthropic-shaped one. Production made it worse
    than the comment: the tool loop's own `openRouterRound` (`tools/run`),
    where every crew task on the openrouter engine goes, was never handed the
    gateway at all, and a run printed one line saying how many calls "go
    direct" and then made them (`directCallsNotice`).

    `deliver.Gateway` now carries both URLs (`URL`, the Anthropic wire, set by
    `-gateway` / `COSTCREW_GATEWAY`; `OpenAIURL`, the OpenAI wire, set by
    `-gateway-openai` / `COSTCREW_GATEWAY_OPENAI`, validated by
    `NormalizeGatewayOpenAI` exactly as `-gateway` is, declared in
    `components.json` for the console, the runner and the bench), and
    `Gateway.RouteFor(engine)` is the one place that decides where a call
    goes: no gateway at all, direct, exactly as before; a gateway that fronts
    the engine's wire, that gateway; any gateway configured and none that
    fronts it (bedrock, which speaks neither wire; openrouter with only an
    Anthropic gateway; anthropic with only an OpenAI one), an error wrapping
    `deliver.ErrNoGatewayRoute` and no request of any kind. Every path asks
    it: `Call` (so `tools/bench` and the console's plan-ask), the tool loop's
    entry (`runToolLoop`) and each openrouter round's own request builder, the
    run's preflight (`noRouteRefusal`, which replaced `directCallsNotice` and
    refuses the whole run before the first call, naming how many tasks are on
    which engine), and the bench's `-live` before its store opens. Through
    the OpenAI-shaped gateway the request is the same OpenAI request at the
    gateway's `/v1/chat/completions`, carrying the very `x-fuse-*` headers
    the Anthropic request carries (`deliver.SetFuseHeaders`, one function for
    both) with the provider key as a bearer token for the gateway to pass
    through, and the response's three settlement headers are read by the same
    `ParseSettlement` (invariant 51), only when the call went to a gateway:
    a header on a direct route is never a charge. A 402 from it is a
    `GatewayRefusal`, a budget refusal that stops the run, as on the other
    wire. An empty run id or agent id refuses before the call on both
    (`deliver.RequireIdentity`).

    What this does not do: it does not make TokenFuse multi-provider or
    translate between wires; it does not give Bedrock a route (none exists);
    it does not check which upstream is actually behind either URL, which is
    the operator's setup, so an Anthropic gateway given as `-gateway-openai`
    would receive an OpenAI body and answer 400 itself; and it changes what a
    run with `-gateway` set and a bedrock or openrouter task does from "goes
    direct, said once" to "refused", on purpose.
    *(gate: `TestAGatewayIsNeverSilentlyIgnoredForAnOpenRouterCall`,
    `TestACallWithNoGatewayRouteForItsEngineIsRefusedBeforeAnyRequest`,
    `TestABedrockCallWithAGatewayConfiguredIsRefused`,
    `TestRouteForNamesTheGatewayThatFrontsEachEnginesWire`,
    `TestWithNoGatewayAtAllEveryEngineStillGoesDirect`,
    `TestAnOpenRouterRequestThroughTheGatewayCarriesTheSameFuseHeaders`,
    `TestCallOpenRouterCarriesTheGatewaysSettlementOnItsResult`,
    `TestHostileSettlementHeadersOnTheOpenAIDoorNeverBecomeACharge`,
    `TestASettlementHeaderOnTheDirectOpenRouterRouteIsNeverACharge`,
    `TestA402FromTheOpenAIGatewayIsAGatewayRefusal`,
    `TestAnEmptyRunOrAgentIDRefusesBeforeAnOpenRouterGatewayCall`,
    `TestGatewayOpenAIIsValidatedLikeGateway` (`internal/deliver`; the
    two that must observe where a call goes replace `http.DefaultTransport`
    with a recorder, so a call that would have left is SEEN leaving and is
    never sent); `TestAnEngineNoConfiguredGatewayFrontsRefusesTheRunBeforeTheFirstCall`,
    `TestAnOpenRouterTaskIsNeverSentDirectWhileAGatewayIsConfigured`,
    `TestAnAnthropicTaskWithOnlyAnOpenAIGatewayIsRefusedAndNeverGoesDirect`,
    `TestAnOpenRouterTaskThroughTheOpenAIGatewayIsChargedItsSettlementPerRound`,
    `TestA402FromTheOpenAIGatewayStopsTheRunAsARefusal`,
    `TestAnOpenRouterRoundRequestThroughTheGatewayCarriesTheFuseHeaders`
    (`tools/run`); `TestLiveOpenRouterWithOnlyAnAnthropicGatewayRefusesBeforeTheStoreOpens`,
    `TestLiveOpenRouterThroughTheOpenAIGatewaySendsTheFuseHeaders`,
    `TestLiveRefusesANonHTTPOpenAIGatewayURLBeforeTheStoreOpens`
    (`tools/bench`); `TestAskPlanWithOnlyAnOpenAIGatewayRefusesASupervisorOnAnthropic`,
    `TestAskPlanForAnOpenRouterSupervisorWithOnlyTheAnthropicGatewayIsRefused`,
    `TestAskPlanForAnOpenRouterSupervisorGoesThroughTheOpenAIGateway`
    (`internal/web`); thirteen `fail` cases and one `pass` case in
    `gates-have-teeth.sh`, each planting one of the faults above and, for
    the `pass` case, rewording a refusal, which the gates must not mind.)*

55. **A task the gateway stopped keeps the charge of every round the gateway
    settled.** costcrew#82, measured 2026-09-23 on the appliance: a run
    stopped by the gateway's per-run budget printed `Spent 0.0406` and
    `The board now carries 0.00` while the gateway's own run total was
    0.2028. Two faults under one symptom. The 402 that stops a run arrives
    as a round that answered nothing, and `AddRound` makes a task settled only
    when every round was, so one empty round turned a task whose earlier
    rounds the gateway had billed into an unsettled one, priced at the
    runner's own estimate; and `execute`'s error path booked nothing at all,
    because the one statement that writes `tasks.live_micros` lived in
    `saveDraft`, which a stopped task never reaches. Now a round that failed
    WITHOUT answering (no tokens counted, no settlement read: a 402 the
    gateway refused before forwarding, a transport error) is not folded into
    the task's settlement (`foldRound`, `tools/run/loop.go`, for both tool
    loops), so the rounds that were settled stay settled, and `execute`
    records the task's charge through the same `recordCharge` a finished task
    books through, on the error path too, when it is above zero. The
    ceiling, the board and the summary then agree on the money the gateway
    billed, and the summary line says so when the gateway's own run total is
    still higher than what reached this runner ("a call it settled never
    reached this runner"). A round that DID answer, with no settlement header
    at all, still makes the task priced by the runner over every round:
    the all-or-nothing rule of invariant 51 is unchanged for it, and a stopped
    task whose first call was refused books nothing, never an invented charge.
    What it does not cover: a task that fails inside `saveDraft` before its
    charge is recorded still books nothing (the call that bought the
    deliverable was settled and `run.total()` counts it, but
    `tasks.live_micros` does not), and a call the gateway settled whose
    response never reached this runner is visible only as the gap the
    summary names, not as a charge on any task.
    *(gate: `TestAStoppedTaskRecordsWhatTheGatewaySettledForItsRounds`
    (both wires), `TestARunStoppedMidTaskBooksTheSettledMoneyOnTheBoardAndLeadsWithIt`,
    `TestTheHeadlineSaysWhenTheGatewaysTotalIsHigherThanWhatWasBooked`,
    `TestAStoppedTaskWithNoSettledRoundBooksNothing`,
    `TestARoundThatAnsweredWithoutAHeaderStillMakesTheTaskPricedByTheRunner`
    (`tools/run`); four `fail` cases in `gates-have-teeth.sh`.)*

56. **The thresholds that bound the crew's authority are the ones the owner
    decided, and a threshold's provenance is one of three markers.**
    `@decided 2026-10-04`: the owner halved the two money thresholds in
    `roles.yaml`, T.anomaly from USD 5,000 to USD 2,500 (`value_cents`
    250000) and T.urgent from USD 25,000 to USD 12,500 (`value_cents`
    1250000), and kept the other five at their draft values, T.firstpass 80%
    over two sprints, T.stale 3, T.stale_days 7, T.untagged 10% of the desk's
    month, T.migration 15%. All seven were drafted `@claude 2026-09-02` and
    are now recorded as decided on 2026-10-04. T.anomaly is the figure
    `finops.Supervise` compares an option against (invariants 27 and 53), so
    the same option is a different decision before and after: a USD 3,000
    option in a class the analyst link owns was selected by the supervisor
    under the draft and is carried to its owner now. T.urgent is not read by
    any code yet: it is the supervisor's own text ("unless a single item is
    over T.urgent") and the card's figure, so what this change gives it is
    the new number and the same checks on its text, not a new behaviour.

    `crew.ValidProvenance` is the vocabulary, checked at load by
    `mustLoadRoles` (a bad one panics at package init, like a class naming a
    threshold that does not exist) and again from the shell by
    `scripts/roles-are-bound.sh`'s fifth property: `@claude`, `@decided
    YYYY-MM-DD` (a real calendar date), or `@measured <how> YYYY-MM-DD`.
    There is no marker carrying the owner's name, because a decision in a
    public repository is a paraphrase under `@decided`, never an attribution.
    A marker that is empty, padded, multi-line, holds a control character or
    is over 200 bytes is refused, so a second marker cannot ride on the first
    one's line. The shell check reads the shape only; the calendar-date
    check is the loader's.
    *(gate: `TestTAnomalyIsTwoAndAHalfThousand`,
    `TestTUrgentIsTwelveAndAHalfThousand` (each also requires the card's
    display text and the cents to say one amount),
    `TestEveryThresholdIsMarkedDecidedOnTheDayItWasDecided`,
    `TestTheFiveThresholdsTheOwnerKeptKeepTheirValues`,
    `TestProvenanceVocabulary`,
    `TestRolesAreBoundRefusesAThresholdWithAnUnrecognisedProvenance`,
    `TestRolesAreBoundRefusesAThresholdWithNoProvenance`,
    `TestRolesAreBoundAcceptsAMeasuredProvenance` (`internal/crew`);
    `TestAnOptionOfThreeThousandDollarsIsCarriedToTheOwner`,
    `TestTAnomalyBoundaryIsTwoThousandFiveHundredDollarsToTheCent`,
    `TestASupervisorOwnedClassOverTheDecidedTAnomalyIsCarried`
    (`internal/finops`, the figures as literal cents on purpose: the older
    boundary tests read the threshold from the data and follow it wherever
    it goes, which says nothing about where it is). Eight `fail` cases and
    one `pass` case in `gates-have-teeth.sh`.)*
58. **An admin may answer a decision addressed to somebody else, and it is
    never silent.** `@decided 2026-10-04`: `mayAnswerFor`
    (`internal/web/decisions.go`) lets the request's own owner or any admin
    apply or refuse a carried option, and that stays, as an emergency path (an
    owner on leave, an owner who has left). Until now nothing recorded that a
    stamp was not the owner's: the option said `decided_by` the admin and read
    the same as an answer from the person it was asked of, and a refusal a
    person made was not journaled at all (the only producer of
    `option_refused` was the save-time gate). Now an answer is a
    `crew.Answer`, which says whose stamp it is. The owner's own answer
    (the viewer's username is the request's owner, admin or not) needs no
    reason and is marked `answered_as` `owner`. An admin who is not that owner
    must give a reason, in a form field that appears only for them
    (`behalf_reason`): required, trimmed, at most `crew.BehalfReasonMaxBytes`
    (500) bytes, refused rather than truncated when over, valid text with no
    control character other than a newline or a tab, no line or paragraph
    separator, no text-direction override, and not only zero-width
    characters (`crew.ValidBehalfReason`, the one function). Markup is not
    refused: it is stored as typed and every page that shows it escapes it.
    A refusal still needs its own reason for refusing, so an admin refusing
    for an owner gives two.

    The check is below the handler as well as in it: `Answer.Validate` runs
    first in `finops.ApplyAs` and `crew.RefuseOption`, so a caller that forgot
    the handler's check still changes nothing without a reason, side effect
    included (`finops.Apply`, the supervisor's own act, is `ApplyAs` with no
    answer marking). What is then recorded, for both apply and refuse: the
    option (`artifact_options.on_behalf_of` and `behalf_reason`, new columns,
    `crew.EnsureOptionBehalf` for an installation from before, empty for every
    old answer and for every owner's own), the journal entry and the bus event
    (`option_applied` at `info`, `option_refused` at `low`: the payload carries
    `answered_by`, `answered_as` and, only for an admin's answer for somebody
    else, `on_behalf_of` and `on_behalf_reason`), and the decision card, which
    gained an "Answered" panel saying "answered by the owner, X" or "X
    answered on behalf of owner Y" with the reason, and the task page's option
    list, which says "On behalf of". The marking is in the event payload and
    not in the envelope's own `on_behalf_of` field on purpose: that field is
    a delegation chain whose entries must be `agent://` or `user://` URIs
    (agent-passport SPEC 5.1), and a console username is neither. The journal
    recorder writes the same key top-level when the chain is passed, so the
    journal reads `on_behalf_of` either way.

    What this does not do: it does not check that the class is one an admin
    should answer (there was never a class check on this path and none is added);
    it does not tell the owner that somebody answered for them, beyond the card
    they would see and the entry in the journal; and an owner who is also an
    admin answers as the owner, by username, whatever the role they hold.
    *(gate: `TestAnAdminAnsweringForAnotherOwnerMustGiveAReason`,
    `TestAnAdminRefusingForAnotherOwnerMustGiveAReasonToo`,
    `TestAnAdminAnswerWithAReasonIsMarkedOnBehalfOfTheOwner`,
    `TestAnAdminRefusalWithAReasonIsMarkedOnBehalfOfTheOwner`,
    `TestAnOwnersOwnAnswerCarriesNoOnBehalfOf`,
    `TestAnOwnersOwnRefusalIsJournaledAsTheOwnersAndCarriesNoOnBehalfOf`,
    `TestAnAdminAnsweringTheirOwnDecisionIsTheOwner`,
    `TestAnOperatorWhoIsNotTheOwnerIsStillRefusedWhateverReasonTheyGive`,
    `TestAnOnBehalfReasonIsCappedPlainAndEscaped` (nine hostile shapes, the
    cap exactly, and markup stored as text and rendered escaped on two
    pages), `TestTheReasonFieldAppearsOnlyWhenAnsweringForSomeoneElse`,
    `TestTheDecisionCardNamesWhoAnsweredAndForWhom`,
    `TestAnOnBehalfAnswerStillNeedsTheCSRFToken`,
    `TestBothAnswerEventsReachTheBusWithTheirMarking` (a console teed onto the
    bus, so the emitter's own severity check is what a line in the file
    proves) in `internal/web`; `TestBehalfReasonIsRequiredCappedAndPlain`,
    `TestAnAnswerValidatesItsOwnShape`,
    `TestRefuseOptionMarksAndJournalsWhoAnsweredAndForWhom`,
    `TestRefuseOptionOnBehalfWithNoReasonChangesNothing`,
    `TestAnswerDataAddsNothingForTheSupervisor`,
    `TestEnsureOptionBehalfAddsTheColumnsSafelyTwice` in `internal/crew`;
    `TestApplyAsRefusesAnAnswerOnBehalfWithNoReasonBeforeAnySideEffect`,
    `TestApplyAsOnBehalfOfAnOwnerMarksTheOptionAndTheEvent`,
    `TestApplyAsAnOwnersOwnAnswerCarriesNoOnBehalfOf`,
    `TestApplyForTheSupervisorAddsNoAnswerFields` in `internal/finops`.
    Held from outside this change: `TestEveryWriteRouteChecksCSRF` (the two
    option routes are unchanged) and invariant 50's walk,
    `TestEveryWireTypeIsEmittedWithASeverityTheEnvelopeAccepts`, which reads
    the new `option_refused` emit site. Nine `fail` cases and one `pass` case
    in `gates-have-teeth.sh`, each undoing one piece: the handler's reason
    check, the owner-versus-other split in both directions, the validator, the
    cap, the reason in the event, the refusal's journal entry, the card's
    wording and the refusal event's severity.)*
57. **Every analyst family names, in a closed list, what it decides alone and
    what it hands up, or says in writing why a list is empty; and the never
    list carries the clause the runner enforces.** `@decided 2026-10-04`:
    eight families had an empty `decides_alone` (finops-partner,
    ai-spend-analyst, executive-reporter, governance-analyst,
    data-quality-analyst, benchmarking-analyst, sustainability-analyst,
    intake-triage) and five an empty `hands_up` (benchmarking-analyst,
    sustainability-analyst, deep-analysis, intake-triage, migration-watch),
    each with only prose beside it, so the options block, the card and the
    prompt had nothing closed to check against. The lists are written from
    the prose, and `scripts/roles-are-bound.sh` refuses an empty one from now
    on. The mapping, one line each, so a reader can overrule one:

    - finops-partner decides alone `commentary.variance` and
      `commentary.showback`: its brief per team is what moved and why
      (variance), narrated for that team (showback).
    - ai-spend-analyst decides alone `commentary.variance`: the analysis is
      cost per agent and per model with the trend, a written account of how
      the AI desk's spend moved. Its "ranked options" for model routing stay
      prose: the nearest class, `recommendation.rightsizing`, needs the
      `propose-only` right and `recommendation.commitment` needs
      `budgets-read`, which none of this family's skills grant, and the gate
      refused both as a rights gap. Adding a right is a larger decision than
      writing a list and was not taken here.
    - executive-reporter decides alone `commentary.variance`: the pack is
      four numbers and the reason each moved.
    - sustainability-analyst hands up `explainer.publish`: "publishing
      anything". A deliverable of its own now owes an options block naming it
      (`AllowsNoOptions` is false), which is what "restricted: propose only"
      reads as.
    - deep-analysis hands up `agent.*`: "its own guard, always". A guard is
      changed by re-briefing the agent, which `agent.*` covers (the owner's).
      This is the least certain mapping.
    - migration-watch hands up `anomaly.accept`: "a step that costs more than
      T.migration over plan" is an overrun for the supervisor to accept as
      real spend. Also uncertain.

    Where the prose names something no class covers, the family keeps the
    prose and an explicit exemption: `decides_alone_exempt` for
    governance-analyst (an evidence pack), data-quality-analyst (a report;
    the halt it can cause is the supervisor's), benchmarking-analyst (a
    comparison, and it is onboarding), sustainability-analyst (a report, and
    it is restricted) and intake-triage (the queue was retired);
    `hands_up_exempt` for benchmarking-analyst (onboarding, nothing to hand
    up) and intake-triage. That is five and two against an aim of none, and
    each is a choice to leave a list empty rather than invent a class:
    converting one means naming a class, which is the owner's call.
    `TestTheExemptionsAreExactlyTheOnesDecided` makes a new exemption a
    decision, not a quiet edit.

    The gate's rules: an analyst-link family with an empty list and no
    exemption is refused (`EMPTY LIST`); an exemption under 40 characters is
    not a reason (`THIN EXEMPTION`); an exemption beside a written list is a
    stale claim (`STALE EXEMPTION`); an analyst family may decide alone only a
    class the analyst link owns (`NOT THE ANALYST'S`). The supervisor is held
    to none of this, its authority being `decides_alone` plus `hands_to_owner`
    (invariant 23).

    The sixth clause of the never sentence, "act on a task somebody blocked",
    is the sixth entry of `never:`. It had been kept out of the gated list
    because nothing here enforced it. The runner does: `tools/run`'s
    `workable` drops every blocked task before anything is priced or called,
    and `TestABlockedTaskIsNotWorkedAround` holds it. `never_bound` pairs the
    clause with that test, and the gate refuses a binding whose clause left
    the list (`BINDING WITHOUT CLAUSE`) or whose test is gone (`DANGLING
    NEVER`). The other five clauses are not bound by this: they are the
    prompt's wording and the class ownership of `purchase`, `infra.change`
    and `vendor.negotiate`. What `workable` alone does not cover is a task
    blocked while its call is already in flight; that window was this
    invariant's open limit until invariant 66 closed it.
    *(gate: `TestTheDecidesAloneListsAreWrittenFromTheProse`,
    `TestTheHandsUpListsAreWrittenFromTheProse`,
    `TestEveryAnalystFamilyHasBothListsOrAReasonedExemption`,
    `TestTheExemptionsAreExactlyTheOnesDecided`,
    `TestMayDecideAndEscalatesFollowTheWrittenLists`,
    `TestARestrictedSustainabilityAnalystNowOwesAnOptionsBlock`,
    `TestTheNeverListCarriesTheBlockedClause`,
    `TestTheBlockedClauseIsBoundToTheRunnersTest` and eight tests that run
    `scripts/roles-are-bound.sh` on a planted copy of `roles.yaml`
    (`TestRolesAreBoundRefuses...`, `TestRolesAreBoundAccepts...`), all in
    `internal/crew/roles_lists_test.go`; `TestABlockedTaskIsNotWorkedAround`
    (`tools/run`). Ten `fail` cases and one `pass` case in
    `gates-have-teeth.sh`, each switching one property of the shell gate off
    or undoing one piece of the data.)*

59. **The HTTP edge: what every response carries, how much of a request is
    read, and how long the server waits on a peer.** `@claude` 2026-10-07,
    three defects found by reading the HTTP surface, none by a test, each with
    one fix and one family of gates (`internal/web/edge.go`, new, holds the
    second and third; the first is in `practice.go`).

    *The downloadable results page escaped nothing.* `exportResultsHTML`
    (`GET /export/results.html`) wrote the anomaly rows' source, service, day,
    cause and cause kind, and the oldest open day, into a file with
    `fmt.Fprintf` and a raw `%s`. Service and cause come from an imported FOCUS
    file (`connectors/tokenfusefocus.go`: `ServiceName`, `x_agent_id`), so a row
    whose `ServiceName` is a script tag became a script in a file a person saves
    and opens in a browser with no console, and so no header, around it. It is
    now one `html/template`, executed once into a buffer, so every value is
    escaped by the context it lands in; the filename in `Content-Disposition`
    goes through `mime.FormatMediaType` for the same reason (the period is read
    from the store). The structural gate is narrow on purpose:
    `TestResultsExportHasNoHandWrittenHTMLWriter` walks `go/ast` over that one
    function and refuses any `Fprint*`, `Sprintf`, `Write` or `WriteString` in
    it, and requires exactly one template `Execute`. A repo-wide rule (no `%s`
    of a non-constant into HTML) was tried on paper and rejected: `authPage`
    interpolates two fragments that are escaped before they reach it and
    `pages.go` builds SVG path data with `%.1f`, so it would fire on correct
    code and be deleted, the failure invariant 1 already names for a gate that
    fires on prose. `TestNoPageIsBuiltWithTextTemplate` holds the other half:
    no non-test file in the package imports `text/template`. The other writers
    were read for the same shape and are NOT changed here: the login and
    signup page (`authPage`) is clean (the message is `htmlEscape`d, the CSRF
    token is hex, the joining-code field is a constant); `exportResultsMD` and
    `exportExecPacket` write Markdown with the same raw values (a `|` or a
    newline in a service name breaks their tables, and a Markdown viewer that
    renders raw HTML renders a script tag); the CSV exports (`export.go`) carry
    no formula guard, so a cell starting with `=` opens as a formula in a
    spreadsheet. Those three are reported, not fixed.

    *No response carried a browser-side defence.* `Server.ServeHTTP` now sets,
    before any handler and so on every response including `/login`,
    `/healthz`, `/static/`, every export, the 404 and the 413:
    `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
    `Referrer-Policy: same-origin`, and a Content-Security-Policy of
    `default-src 'none'; style-src 'self' 'unsafe-inline'; form-action 'self';
    base-uri 'none'; frame-ancestors 'none'`. That is the strictest policy the
    pages as they stand satisfy: no template holds a `<script>`, an event
    handler, a `javascript:` URL or any resource but `/static/app.css`, so
    scripts fall to `default-src 'none'` and are allowed nowhere. The one
    exception to that was Sign out, a link whose `onclick` submitted a hidden
    form; it is a form with a submit button now (`nav .signout button`, the
    same box as a nav link, 28.5px against 28.5px at 1440x1020 and 31px against
    31px at 375px, so the sidebar's measured height does not move). The one
    inline allowance is `style-src 'unsafe-inline'`, for the `style=`
    attributes the templates carry and the inline styling of the login page and
    the report; it cannot run code, it is the only directive that allows
    anything inline (`TestTheContentSecurityPolicyAllowsNoScript` refuses it
    anywhere else, and refuses `unsafe-eval`, wildcards and `http(s):`), and
    tightening it means moving 63 `style=` attributes into the stylesheet
    (@measured `grep -o 'style="' internal/web/templates/*.html
    internal/web/server.go | wc -l` 2026-10-07).
    `Strict-Transport-Security: max-age=15552000` (180 days, no
    `includeSubDomains`, no `preload`) is sent only where the cookie posture
    says TLS is in front (`s.behindTLS || r.TLS != nil`, the expression
    `setCookie` uses), because it is a promise about the host that an operator
    cannot withdraw from a browser that has heard it. What it does not do: it
    sets no `Permissions-Policy` and no report endpoint (`Cache-Control` is
    invariant 79's);
    and the CSP is not in force for a saved copy of a download, which is why
    the escaping above is the defence for that file.

    *No body was capped and one timeout was set.* `limitBody`, called from
    `ServeHTTP` before any handler, refuses a body over its cap with 413 and a
    plain message and `Connection: close`, and no handler runs for it, so it
    changes nothing by construction (a per-handler `MaxBytesReader` was not
    chosen: forty POST handlers read forms their own way, several ignore the
    parse error, and "reload the page and try again" is the least useful
    answer for a body that was too big). The cap is 1 MiB; `/intake/check` is
    `maxIntake + 64 KiB` of multipart envelope; `/intake/apply` is
    `6*maxIntake + 64 KiB`, because it carries the checked file back in a form
    field and a browser URL-encodes a newline as `%0D%0A`, so a file of
    exactly the cap honestly arrives at six times it. A declared
    `Content-Length` over the cap is refused without reading a byte (so
    `Expect: 100-continue` is answered before the body is sent); a declared one
    at or under it is streamed through `http.MaxBytesReader`; a body with no
    declared length is read to the cap plus one byte and refused if longer,
    the only way to give a chunked body a 413 rather than a truncated form.
    The old position was not "nothing": `ParseForm` stops a urlencoded body at
    10 MiB, but `PostFormValue` and `ParseMultipartForm` keep `maxMemory` in
    RAM and spool the rest of a multipart file to a temporary file with no
    bound, which is what `/intake/check` did with `maxIntake` as the memory
    figure and a `LimitReader` on only the one file part. The same change
    closes a smaller fault there: the upload was read through
    `io.LimitReader(f, maxIntake)`, so a file one byte over was previewed as its
    first 2 MB, cut mid-row; it is read to one byte past and refused with the
    reason (`errTooBig`, also applied to the pasted box and to `/intake/apply`'s
    `file` field). `web.NewHTTPServer` is the one place the `http.Server` is
    built (`cmd/costcrew/main.go` called it a literal before): `ReadHeaderTimeout`
    10s as before, `ReadTimeout` 60s, `WriteTimeout` `2 * planAskTimeout` (180s)
    and `IdleTimeout` 120s. `WriteTimeout` is derived from the one handler that
    waits on something outside the process, the supervisor's plan-ask, which
    waits on a model up to `planAskTimeout` (90s, the figure `planning.go` used
    as a literal and `deliver/call.go` still does for its own client); a shorter
    one would cut off a response whose call was already paid for. Every other
    page answered in under a second: `@measured` 2026-10-07, `curl` with a
    cookie jar against `go run ./cmd/costcrew -data <scratch> -addr
    127.0.0.1:8399` on a fresh seeded install, 24 routes (pages, the
    stylesheet, three exports), slowest `/cadence` at 0.68s, then `/kpis` 0.27s
    and `/leadership` 0.27s, every status 200. What this does not do: it limits
    no rate and no count of connections, so a peer that opens many connections
    and sends each slowly is bounded per connection and not in total; the 60s
    `ReadTimeout` means the worst-case 12 MiB `/intake/apply` body needs a
    link of about 1.7 Mbit/s, which only a pathological file (a 2 MB file of
    nothing but newlines) comes near; and an oversized body still costs the
    bytes the server discards before it closes the connection (net/http reads
    up to 256 KiB).
    *(gate: `TestResultsExportEscapesWhatAnImportedRowCarries` (a
    script tag in source, service, day, cause and cause kind, planted straight
    into `anomalies`, each required present escaped and absent raw),
    `TestResultsExportStillSaysWhatItSaid` (the control: the report keeps its
    sections), `TestResultsExportHasNoHandWrittenHTMLWriter`,
    `TestNoPageIsBuiltWithTextTemplate`; `TestEveryRouteCarriesTheSecurityHeaders`
    (every GET and POST route `server.go` registers, the paths `ServeHTTP`
    answers before the mux and a path that does not exist, as a stranger and as
    a signed-in person, failures reported one line per missing header),
    `TestTheContentSecurityPolicyAllowsNoScript`,
    `TestNoPageReliesOnWhatThePolicyForbids` (every served page that answers 200
    and every file in `templates/`, for `<script`, an `on*=` attribute,
    `javascript:`, `<iframe`, `<object`, `<embed`, `@import`, `<img`, an external
    form action and any `<link>` but the stylesheet),
    `TestSignOutWorksWithoutAScript`,
    `TestStrictTransportSecurityFollowsTheCookiePosture`;
    `TestAnOversizedPostIsRefusedAndChangesNothing` (declared, far over and
    chunked; the cadence switch must stay off and the answer carry the headers),
    `TestANormalPostStillWorks` (exactly 1 MiB, the control),
    `TestAStrangerCannotMakeTheLoginFormReadMegabytes`,
    `TestIntakeStillAcceptsAFileUpToItsOwnCap`,
    `TestIntakeRefusesAFileOverItsCapInsteadOfCuttingIt`,
    `TestAnOversizedIntakeUploadIsRefusedAndChangesNothing`,
    `TestIntakeApplyAcceptsTheEncodedFileItCheckedAndRefusesMore`,
    `TestTheServerSetsEveryTimeoutAndOutlastsTheLongestHandler`
    (`internal/web/httpserver_internal_test.go`, in package `web` to read
    `planAskTimeout`) and `TestTheConsoleServesThroughTheServerThatOwnsItsTimeouts`
    (`cmd/costcrew`, reads `main.go`; it is not named in a scenario because
    `features-are-bound.sh` searches `internal/` and `tools/` only). One
    existing test changed: `TestAnOnBehalfReasonIsCappedPlainAndEscaped`'s
    "a megabyte" case now accepts a 413 as well as the 303, since a megabyte of
    reason plus its form fields is over the cap and is refused before the
    reason's validator is asked; it still requires that nothing was applied.
    Sixteen `fail` cases and one `pass` case in `gates-have-teeth.sh`: a
    `Fprintf` back in the report's writer, `text/template` back in its import,
    the CSP not sent, `X-Frame-Options` not sent, the policy allowing script, a
    template needing script again, HSTS sent over plain HTTP, HSTS ignoring a
    handshake this process made, the body cap not applied, a chunked body
    uncapped, the intake check and the intake round trip held to the general
    cap, the intake reading a too-big file in part again, the write timeout not
    longer than a model call, the write timeout unset, and a literal
    `http.Server` back in `main.go`; the `pass` case reorders the policy's
    directives and rewords the 413.)*
60. **The image holds every binary a deployment runs, and its base images are
    named by digest.** costcrew#75, measured on the appliance proving run of
    2026-09-17: the image shipped `costcrew` and `costcrew-run`, while the
    documentation named `costcrew-enforce` (pushes decided budgets to a
    TokenFuse control plane) and `costcrew-idryxsource` (writes the `agents`
    source idryx asks for) as part of closing the loop, and a machine with no
    Go toolchain could not run either. The Dockerfile and `components.json`
    each held a list of the binaries and nothing compared them, so the gap was
    found by an operator and not by a gate. `checked.image: true` on a
    component in `components.json` is now the declaration, the Dockerfile
    builds and copies all four (`costcrew`, `costcrew-run`, `costcrew-enforce`,
    `costcrew-idryxsource`) with the same static flags into the same
    distroless nonroot runtime, and `internal/manifest` reads the Dockerfile
    as text and requires: every declared binary is copied to
    `/usr/local/bin/<name>`, every copied binary is declared, every copied
    binary is built by a `go build -o /out/<name> ./<dir>` whose directory is
    the one the manifest names, and nothing is built and left out of the
    runtime stage. The enforce binary stays a separate entrypoint on purpose:
    the console never invokes it (that separation is why `enforces_nothing`
    is true), so a launcher runs it as its own container from the same image
    with the entrypoint replaced; the README says how.

    The second half is supply chain. Both `FROM` lines name a `sha256` digest
    (the multi-arch index, so the one pin serves amd64 and arm64) with the tag
    kept in a comment beside it, because a tag can be repointed under an
    operator without anyone choosing that. `.github/dependabot.yml` proposes
    the next digest through its `docker` ecosystem, so the pin is kept fresh by
    review. The build-stage `ARG GO_VERSION` was dropped for this: dependabot
    cannot update a tag that is a build argument. CI also gained a
    `govulncheck ./...` step, installed at a pinned version, and dependabot
    gained a weekly `gomod` ecosystem.

    What this does not cover: it reads the Dockerfile, it does not build the
    image, so a copy path that exists in the text and fails in a build is
    caught by the release workflow's build and not here; it does not check
    that a digest is the current one or that it exists in a registry (dependabot
    and the build do); and the new `govulncheck` and dependabot entries are CI
    and repository configuration, held by nothing in this repository's tests.
    *(gate: `TestTheDockerfileShipsExactlyTheBinariesTheManifestSaysItDoes`,
    `TestTheImageCarriesTheEnforceAndIdryxSourceBinaries`,
    `TestEveryBaseImageIsPinnedByDigest`,
    `TestTheDockerfileComparisonSeesEachWayTheyCanDisagree` (the comparison on
    Dockerfiles written for the purpose, so a parser regression cannot pass the
    real-file test by seeing nothing) and
    `TestADigestPinIsRecognisedOnlyWhenItIsThere` in `internal/manifest`; the
    first and the third were red on the unfixed Dockerfile with the missing
    binaries and the two tag-only `FROM` lines named. Four cases in
    `gates-have-teeth.sh`: a declared binary not copied, a base image back to a
    tag, the comparison ignoring a missing copy (each `fail`), and a reworded
    comment above a digest, which must not trip it (`pass`).)*
61. **A session token is never stored.** `StartSession` generated 32 random bytes, handed them to the
    browser as the cookie, and wrote the same string into `sessions.token`, so
    anybody able to read `app.db` (a backup, a volume snapshot, a file read
    through some other fault) held every live login and could present it as
    is. Now the cookie is unchanged and the database holds `sessions.token_hash`,
    the hex SHA-256 of it (`auth.sessionKey`); `SessionUser` and `EndSession`
    look up by the hash of what the browser sent. SHA-256 and not a slow hash
    because the token is 256 bits from `crypto/rand`: there is no dictionary
    to attack, no salt would add anything, and a slow hash would cost every
    request for nothing. The CSRF token is untouched: it stays the
    HMAC-SHA256 of the cookie value under `.session-secret` (`CSRFToken`), so
    a page rendered before the change still verifies after it.

    The migration (`store.migrateSessions`, run by `Open`) is the part that
    can lose data, so it is stated plainly. A database with the old `token`
    column cannot be carried over: the cookie is the only thing a row could be
    hashed from, and it is exactly what must not be kept. **Everybody signs in
    again once, after the upgrade.** The old table is dropped under
    `PRAGMA secure_delete=ON` so its pages are overwritten and not merely
    unlinked, the file is `VACUUM`ed so a copy left in a freed page goes too,
    the write-ahead log is checkpointed and truncated, and the sign-out is
    journaled as `sessions_reset` with the number of sessions ended. A
    database that already has `token_hash` is left alone, so a restart signs
    nobody out. Accounts are not touched. If the vacuum or the truncation
    cannot run, that is a warning the console prints at start
    (`Store.Warnings`), not a silent skip.
    *(gate: `TestTheDatabaseHoldsNoSessionTokenInTheClear` (every column of the
    stored row is compared with the cookie, then the hash is checked against
    SHA-256, then app.db and its -wal are searched for the cookie bytes),
    `TestAHashReadFromTheDatabaseIsNotACookie` (every value read from the row
    is presented as a cookie and must sign nobody in),
    `TestSessionUserSurvivesHostileCookies` (empty, SQL tail, NUL, one
    megabyte, the hash of a real cookie, upper-cased, a space on the end,
    non-ASCII), `TestSessionLifecycleByTheCookieValue`,
    `TestCSRFStaysBoundToTheCookieValue` (recomputes the HMAC independently
    from `.session-secret`), `TestOldClearTextSessionsAreEndedAndErasedByTheMigration`
    (a legacy database built with the driver directly, its marker confirmed
    present in the file first, then absent from app.db and its -wal after Open,
    the accounts intact, `sessions_reset` in the journal) and
    `TestTheMigrationRunsOnceAndKeepsTheSessionsItDidNotWrite` (two restarts).
    Five `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*
    What this does not do: it does not shorten or rotate sessions (twelve
    hours, as before); a cookie stolen from a browser, or read from a process's
    memory, is still a login; and the journal is not encrypted.

62. **Every failed sign-in says the same thing.** A locked account answered
    "locked for another Ns after repeated failures" while an unknown name and a
    wrong password answered "unknown account or wrong password", so three
    wrong guesses at any name and one more would show whether the name
    existed. Now `auth.Authenticate` returns one constant, `auth.LoginRefused`,
    for an unknown name, a wrong password and a locked account (even with the
    right password), and the sign-in form answers all three with the same
    status and the same redirect. The lockout itself is unchanged: three
    failures lock the account for 10 times 2 to the power of the count seconds,
    up to 300, the right password is refused while it lasts, and each wrong
    password is journaled as `login_failed`. A locked account now also pays
    one password hash, as an unknown name already did; it used to return
    before any hashing and was the fast one of the three.

    A per-account lockout lets a stranger lock out a KNOWN account by guessing
    at it. That is the design and this change does not alter it; it only removes
    the way to learn which accounts are there.
    *(gate: `TestEveryFailedSignInSaysTheSame` (also requires that the text names
    no lock and no duration), `TestTheRefusalDoesNotChangeAsFailuresAccumulate`,
    `TestTheLockoutItselfIsStillThere`, `TestALockedAccountCostsAsMuchAsAnUnknownOne`
    (a ratio of minimums over four tries, so a loaded machine slows both sides)
    in `internal/auth`; `TestEveryFailedSignInLooksTheSameFromOutside` in
    `internal/web`, through the real form. Five `fail` cases and one `pass`
    case in `gates-have-teeth.sh`.)*
    What this does not cover: the timing is held for the hash only. A wrong
    password also writes a row and a journal line that an unknown name does
    not, which costs a few milliseconds against a hash of about thirty, and was
    already so; and `/signup` answers "that name is taken", which is open to a
    stranger only while nobody can administer the installation (invariant 10).

63. **The files this console owns are private to the account running it.** The
    data directory was created 0755, the journal 0644, and `app.db` with its
    `-wal` and `-shm` took the process umask, so on an ordinary host any local
    user could read every username and decision in the journal and the whole
    database. Now `store.Open` creates a directory it makes 0700, creates
    `app.db` 0600 before SQLite sees it (SQLite gives the `-wal` and `-shm` the
    main file's mode, so they are born private), appends to the journal at 0600,
    and after opening chmods `app.db`, `-wal`, `-shm` and the journal to 0600
    whether or not they existed before, so an installation from before this
    change is tightened the first time it starts. A directory that already
    exists is NOT changed: the default `-data` is `.`, the operator's working
    directory, which is theirs. A chmod the filesystem refuses (a mount that
    does not allow it, a file somebody else owns) does not stop the console, and
    is not silent either: it is a warning printed at start. `.gitignore` now
    names `.session-secret`, `*.db-wal`, `*.db-shm` and `events.ndjson`.
    **The passport files (`-stack-passports`) and the `-stack-events` file are
    shared with other services by design and are not made private**: heraldyx,
    idryx, genaryx and trailryx read them, usually under another account, and
    making them private would stop the integration with no error on this side.
    The passports stay 0644. The event stream is created by agent-stack-go,
    whose v2 writes it 0640 (its invariant 29): the stack's group reads it and
    no other account has access, and the launchers give every reader that group
    (stack-single invariant 41; stack-k8s's fsGroup 10001). `@decided
    2026-10-19`: the stream's test holds that rule, group read required and
    other access refused, in place of the 0644 it held before v2. Red first on
    `origin/main` (agent-stack-go v1.3.0): "the -stack-events file has mode
    0644: other accounts have access to it". The mode is the dependency's, so
    no teeth case can plant it in this repository; the passport case below
    still plants its own.
    *(gate: `TestTheDataDirectoryIsPrivateWhenTheStoreCreatesIt`,
    `TestAnExistingDataDirectoryKeepsItsMode`, `TestEveryFileTheStoreCreatesIsPrivate`
    (measured on the files actually created, `-wal` and `-shm` included, on two
    successive starts, because the second start recreates them),
    `TestFilesFromBeforeTheChangeAreTightenedOnOpen`,
    `TestTheJournalIsCreatedPrivateByTheFirstAppend`,
    `TestTheSessionSecretAndTheDatabaseFilesCannotBeCommitted`,
    `TestAChmodTheFilesystemRefusesIsAWarningNotSilenceNotAnOutage` in
    `internal/store`; `TestSharedFilesStayReadableByOtherServices` in
    `internal/stack`, which holds the deliberate non-change. Seven `fail` cases
    and one `pass` case in `gates-have-teeth.sh`.)*
    What this does not do: the pre-created `app.db` closes the window in which
    `-wal` and `-shm` could exist at the umask's mode, but that window is not
    separately tested, because the chmod after opening hides it from any test of
    the final state; the `-data` directory of an installation that already
    exists keeps whatever mode it has, which is the operator's to tighten; and a
    deployment where a second account reads this directory (a sidecar, a backup
    job) will find it closed.

64. **The console makes no outbound call of its own; `deliver.Call` is the one
    route, and only behind `-gateway`.** README.md and the Dockerfile said the
    console makes no outbound call while serving a page, and this file listed
    that as a decision with no gate. The exception is real, and since
    invariant 74 there is a second, named the same way below:
    `POST /sprint/plan/ask` calls a model through `deliver.Call`
    (`internal/web/planning.go`), refusing when neither `-gateway` nor
    `-gateway-openai` is set (invariant 33). A `go/ast` walk over every non-test
    file in `internal/web` and `cmd/costcrew` now refuses any reference to an
    outbound client or request: `http.Client`, `http.Get`, `Post`, `PostForm`,
    `Head`, `NewRequest`, `NewRequestWithContext`, `DefaultClient`, `Transport`,
    `DefaultTransport`; `net.Dial*`, `net.Dialer`, `net.Lookup*`, `net.Resolver`;
    `exec.Command` and `exec.CommandContext`; an import of `net/smtp`,
    `net/rpc` or `net/http/httputil`. Import aliases are resolved, and a dot
    import of `net/http`, `net` or `os/exec` is refused by name because the walk
    cannot read it. `deliver.Call` must appear in exactly one place, the
    plan-ask handler. A second walk follows the module's own imports from both
    roots and requires that, among the packages reached, only the named doors
    build outbound requests and `internal/enforce` is not reached at all. The
    doors are a map in `internal/web/egress_test.go`, each with its reason and,
    where given, the one file the construction must stay in: `internal/deliver`
    (the plan-ask) and, since invariant 74, `internal/sso` (discovery, the JWKS
    and the token endpoint of the configured issuer, `client.go` only, built
    only when `-oidc-issuer` is set).

    This is a reading of today's source, the same limit invariants 49 and 50
    state for their own walks. It catches the shapes a reasonable accident
    produces. It does not see a client built through reflection, a function
    value handed in from elsewhere, or anything inside a third-party library the
    console imports (go-spiffe dials the local workload socket; the SQLite
    driver and the standard library are not scanned), and it does not look
    inside `internal/deliver` beyond saying that it is the one door: a new
    exported function there that reaches out would not be seen.
    *(gate: `TestTheConsoleConstructsNoOutboundHTTPClientOrRequest`,
    `TestDeliverCallIsReachedFromExactlyOnePlace`,
    `TestOnlyTheDeliveryPackageAmongThoseTheConsoleImportsReachesTheNetwork`,
    and the two tests of the walk itself, since the real source is clean and the
    gate could otherwise never be seen to go red:
    `TestTheEgressWalkSeesEveryConstructionItNames` (27 snippets, one per shape
    named above, aliases included) and `TestTheEgressWalkLeavesServerCodeAlone`
    (handlers, redirects, cookies, a mux, a server, a listener, `exec.LookPath`,
    a local variable called `http`), all in `internal/web/egress_test.go`. Five
    `fail` cases and one `pass` case in `gates-have-teeth.sh`, each planting one
    construction in a real file.)*

    Invariant 77 adds a third door on purpose: `internal/typryx` is the third
    package the console reaches that builds an outbound request, named in the
    walk's `doors` beside `internal/deliver` and `internal/sso` (invariant 74)
    and held to `typryx.go`. It is reached from `cmd/costcrew` alone, at
    start, never from a page.

65. **Every gateway call names the person it spends for, and a task whose
    analyst has no owner is refused rather than sent with an empty chain.**
    costcrew#73, measured on the appliance proving run of 2026-09-17: the
    runner sent `x-fuse-run-id`, `x-fuse-agent-id`, `x-fuse-budget-usd` and
    (when it had one) `x-fuse-parent-run-id`, never `x-fuse-on-behalf-of`, and
    the control plane folds an owner from the first `user://` entry of that
    chain, so a crew run reached its owner view as "unassigned" while the
    roster named an owner for every agent. Two faults under the one symptom.
    Nothing built the header at all, and the tool loop's Anthropic round
    (`anthropicRoundRequest`, `tools/run/loop.go`) carried a private,
    hand-written copy of `deliver.SetFuseHeaders` that nobody had told about
    any header added since it was written. Now `deliver.Gateway` carries the
    chain (`OnBehalfOf`), `SetFuseHeaders` sends it, and the loop's round
    calls that function instead of its copy, so the Anthropic loop, the
    OpenAI round, `deliver.Call` and the bench set one header set by
    construction.

    The chain is the TokenFuse grammar read from its own parser
    (`chainproof::declared_chain` and `on_behalf_of_header` in the tokenfuse
    gateway, read, not built): one value, comma-separated, root first, entries
    trimmed and empty ones dropped, at most 32 entries, and a value over 4096
    bytes ignored without an error. `deliver.OnBehalfOfChain(host, owner,
    analyst)` builds it as `user://<host>/<owner>` then
    `agent://<host>/costcrew/<analyst>` (invariant 109), `deliver.AnalystOnBehalfOf` for an analyst
    off the roster. An owner is an account name nobody validated for this, so
    it goes in escaped as a path segment (`url.PathEscape`): a comma, a space,
    a control byte or a non-ASCII byte in it cannot add a chain entry or leave
    a byte the gateway's header reader would drop, and an ordinary name is
    unchanged. A chain over the byte cap is refused here, where it can be
    said, instead of sent to be dropped. `@claude`: the escaping is a choice
    this change made; the alternative was refusing odd names, which would lock
    an analyst out of the gateway for the way its owner's account is spelled.

    No owner is no chain. `deliver.RequireIdentity`, the boundary every
    gateway call passes (now including the Anthropic loop's round, which never
    called it), refuses a gateway call with an agent and no chain, naming the
    agent, before a request exists. Earlier than that, `refuseOwnerless`
    (`tools/run`) marks the estimate of a task whose analyst has no owner
    refused, with a verdict that names the analyst, in the dry run, in a live
    run and in `-due`, so `spend()` never starts it and the others go on; and
    `execute` builds the headers before it reserves anything, so a caller that
    skipped pricing still takes nothing from the ceiling. The placeholder
    `unclaimed`, which `crew.SeedRoster` stamps on every agent of a roster
    seeded without `-stack-owner`, is no owner either (the passport and the
    mandate backfill already read it that way): sending it would file the
    crew's spend under a person who is not one. Without a gateway nothing is
    sent to anyone and nothing is refused, so an installation that runs direct
    is unchanged. `@claude`: refusing at pricing only when a gateway is
    configured, not always, is also a choice; refusing always would have
    stopped every direct run on a fresh roster.

    The bench builds every case's gateway before its first call
    (`tools/bench/gateway.go`), so one ownerless case refuses the whole run
    with nothing spent. The console's own planning call
    (`internal/web/planning.go`, `askPlan`) names the person who clicked as
    the root and the supervisor as the agent, not the roster's owner of the
    supervisor: that money is spent on this person's request.

    What this does not do: it does not check that the owner is a person
    TokenFuse knows (it folds whatever `user://` root it is given, and the
    identity map's unit owner still wins where one is configured); it does not
    make a direct call, with no gateway, attributable to anyone; it does not
    prove the chain with a token (the gateway reads a declared chain as a
    claim unless an issuer is configured, that repository's invariant 31);
    and the placeholder rule is a string match on `unclaimed`, so an account
    that really is called that is refused as an analyst's owner (it is still a
    person when it is the one asking the console for a plan).
    *(gate: `TestTheChainIsTheOwnersUserRootThenTheAnalystsAgent`,
    `TestAnAnalystWithNoOwnerGetsNoChainAndIsNamed`,
    `TestHostileOwnersCannotForgeOrBreakAChain` (eleven owner shapes judged by
    a Go copy of the gateway's parser: two entries, the first a `user://` root
    that decodes back to the owner),
    `TestAChainTheGatewayWouldSilentlyIgnoreIsRefusedHere`,
    `TestEveryRequestShapeCarriesTheOnBehalfOfChain`,
    `TestAGatewayCallWithNoOwnerChainIsRefusedBeforeAnyRequest`,
    `TestNoGatewayNeedsNoOwnerChain`, `TestAnUnclaimedRosterOwnerIsNoOwner`
    (`internal/deliver`); `TestEveryRoundOfAnAnthropicTaskCarriesTheAnalystsOwner`,
    `TestEveryRoundOfAnOpenRouterTaskCarriesTheAnalystsOwner`,
    `TestAHostileOwnerStillGivesTheGatewayExactlyTwoEntries`,
    `TestAnAnalystWithNoOwnerIsRefusedBeforeAnyCall`,
    `TestWithAGatewayAnOwnerlessAnalystsTaskIsRefusedWhenItIsPriced`,
    `TestARunSkipsAnOwnerlessAnalystsTaskAndStillRunsTheOthers`,
    `TestTheToolLoopAndDeliverCallSendTheSameFuseHeaders` (a recording
    gateway, the loop's round and `deliver.Call` fed one `Gateway`, the two
    recorded `x-fuse-*` sets compared, both wires) (`tools/run`);
    `TestLiveSendsTheAnalystsOwnerOnEveryCase`,
    `TestLiveRefusesBeforeAnyCallWhenACasesAnalystHasNoOwner` (`tools/bench`);
    `TestThePlanAskNamesTheAskingPersonAsTheRoot`,
    `TestAHostileUsernameCannotReshapeThePlanAsksChain` (`internal/web`).
    Twelve `fail` cases and two `pass` cases in `gates-have-teeth.sh`, each
    planting one of the faults above: the header left out of
    `SetFuseHeaders`, the loop's round back on a private copy, the escaping
    removed, the empty-owner refusal removed, the door's chain requirement
    removed, the pricing refusal switched off, the chain left off the
    runner's, the bench's and the console's `Gateway` (three cases), the
    console's root taken from the roster, the placeholder accepted, the byte
    cap removed; the two `pass` cases reword a refusal, which the gates must
    not mind.)*

66. **A task a person blocks while its call is in flight does not get its
    deliverable, and the call it already paid for is still recorded.**
    Invariant 57 named this as its open limit: `workable` drops every blocked
    task before anything is priced or called, and once the model had answered
    nothing looked again, so a person's order to stop was undone by an answer
    that arrived after it. `saveDraft` now writes the artifact with one
    statement that refuses a blocked task (`INSERT ... SELECT ... WHERE NOT
    EXISTS (SELECT 1 FROM tasks WHERE id = ? AND state = 'blocked')`), so the
    look and the write cannot be separated by a click, and returns
    `errTaskBlockedMeanwhile` when it wrote nothing. `execute` turns that into
    the discard: no draft, no options, the person's block and its reason
    untouched; the charge of every round the gateway settled for the call
    booked through the same `recordCharge` a stopped task uses (invariant 55)
    and counted against the run; the call's `tool_call` event still emitted,
    since the call happened; and a line, `DISCARDED: the answer came back after
    a person blocked the task, so no draft was saved; the call cost ...`.
    `execute` returns `answerDiscarded`, which `spend` counts on its own: not
    a refusal (the run goes on), not a failure (the task is already blocked,
    and `spend` marking it blocked again would overwrite the person's reason
    with "the engine did not answer"), and not done. The summary line gains
    `, N discarded (blocked by a person while the call was in flight; the call
    was still paid for)` only when N is above zero, so a run that discarded
    nothing reads as it always did.

    What this does not cover: a block that lands after the draft statement
    finds a draft already written, which is a person blocking a task that has
    a draft and is left alone. A call that FAILS while a person has blocked
    its task no longer replaces the person's reason either: `spend`'s error
    branch writes "the engine did not answer" only `WHERE ... AND state <>
    'blocked'`, so a task nobody blocked is still blocked with the runner's
    reason and a person's block keeps theirs
    (`TestAFailedCallLeavesAPersonsBlockReasonAlone`, red on the unguarded
    update with the person's reason replaced by "the engine did not answer:
    anthropic answered 502"; control
    `TestAFailedCallOnAnOpenTaskIsStillBlockedWithTheRunnersReason`).
    *(gate: `TestATaskBlockedWhileItsCallWasInFlightGetsNoDeliverable`,
    `TestATaskBlockedDuringAToolRoundBooksBothRoundsAndSavesNothing`,
    `TestSaveDraftWritesNothingForABlockedTask`,
    `TestARunLeavesAPersonsBlockAloneAndCountsTheDiscardedAnswer`,
    `TestATaskNobodyBlockedStillGetsItsDeliverable`,
    `TestAFailedCallLeavesAPersonsBlockReasonAlone`,
    `TestAFailedCallOnAnOpenTaskIsStillBlockedWithTheRunnersReason` (`tools/run`; the block is
    made from inside a fake gateway's handler, between the request arriving
    and the response going back, which is where a person's click lands in a
    real run). Five `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: the guard taken out of the insert, the charge not
    booked on the discard path, the run overwriting the person's reason, the
    discard line not printed, the discard not counted in the summary, and the
    error branch's guard taken out; the `pass` case rewords the tail of the
    discard line.)*
67. **A cloud provider's own bill reaches the crew as real money, to the
    cent, and never beside the generated estate.** costcrew#68. Until this,
    no cloud bill reached the crew: `aws-data-exports` and
    `gcp-billing-export` were catalogue entries marked documented, and the
    only FOCUS reader (`tokenfusefocus.go`) requires the gateway's own `x_`
    columns and refuses a plain cloud file. `cloudFocusReader`
    (`internal/connectors/cloudfocus.go`) is now registered for both ids, so
    both are Built by invariant 22's derivation. It reads a FOLDER (no S3
    client, no BigQuery client in this binary) of FOCUS Cost and Usage CSV or
    CSV.gz, walked recursively over regular files only. It asks for columns
    by name: `BilledCost`, `BillingCurrency`, `ChargeCategory`,
    `ChargePeriodStart`, `ChargePeriodEnd`, `ProviderName`, `ServiceName`,
    `SubAccountId` (a cell may be empty), and reads `ChargeClass`, `InvoiceId`
    and `Tags` (or Google's `x_Tags`) when present. Which versions: FOCUS 1.0
    and 1.2 column sets are accepted; 1.0 was measured on a real AWS file
    (451 rows, 48 columns, read locally and never committed), 1.2 only from
    the spec and AWS's dictionary against a hand-written fixture; the header
    of `cloudfocus.go` pins this and what was not looked at. The GCP entry
    stays a separate id (ids are stable) running the same engine over a CSV
    flattened from Google's BigQuery FOCUS view; nothing in it was measured
    against a real Google export, and `ProviderName` values for both
    providers are assumptions the `provider_names` setting overrides.

    A row becomes an exact-micros row in `cloud_focus_rows`, keyed
    `(connector, file sha256, row number)` so the same bytes twice change
    nothing, and `charges` is rebuilt for each day an import touched: one row
    per (service, team, category, invoice), summed in micros and rounded to
    cents once, `provenance` the connector id and never NULL (NULL means
    generated, and invariant 24 depends on that). BilledCost goes through
    `money.ParseMicros` after an exact, textual expansion of E notation, which
    the FOCUS numeric format allows and `ParseMicros` does not; no float64 is
    involved and one row over a billion is refused before it can wrap an
    int64. All five ChargeCategory values land under their own name, so every
    `category='Usage'` sum (budgets, commitment eligibility) excludes a
    Purchase, Tax, Credit or Adjustment; a negative BilledCost is kept, since
    FOCUS allows it and a real month nets usage against credits to nothing,
    which the board must show as two lines; a row longer than a day (AWS
    writes the month's Tax as one row) lands whole on the day it starts, not
    spread, because whole cents per day lose up to half a cent each day under
    an even split. Currency other than USD, a category outside the five, a
    ChargeClass other than Correction, a provider the connector does not
    read, a bad timestamp, a ragged row and a cell over its cap are refused as
    that row, by name. A file that fails part way is refused whole inside its
    own SAVEPOINT. The team comes from the Tags key named by `team_tag`
    (default `team`, several tried in order); a row without it is shared cost
    and the sentence counts both. A file overwritten in place with new content
    (AWS revises a period this way) replaces its earlier version's rows, but
    only once the new file was read to its end, so a half-synced revision
    leaves the earlier one standing. Invariant 24 applies unchanged: while
    generated charges exist the import is refused unless the operator gives
    the replace-generated yes, which the connector page now offers for these
    two ids.

    The folder is not trusted, and these readers carry bounds the gateway
    reader lacks: `max_file_mb` on disk (default 4096), `max_unpacked_mb` for
    what a gzip may inflate to (default 20480), 1 MiB per CSV record (an
    unterminated quote would otherwise be read and held to the end of the
    file), a symlink is never opened, 50,000 files, 20 refusals kept however
    many rows fail, a 64-bit overflow of the file's absolute total refuses the
    file. A setting that is not a number is refused, never read as no limit.

    What this does not do: it does not feed `commitments` (a Purchase row is
    money on the bill, not coverage or utilisation); two versions of one
    period in different folders count twice (the connector asks for "overwrite
    existing data export file" and a sync with deletion); charges are rounded
    per (day, service, team, category, invoice) group, so a group of many tiny
    rows can lose sub-cent money that `cloud_focus_rows` still holds exactly;
    a BilledCost with more than six decimals is rounded to micros per row (a
    real file's 451 rows summed to -0.0000000014 and import as -0.000005);
    Parquet and zip are not read and are counted out loud; and no desk page
    marks real against generated money the way the AI page does.
    *(gate: `TestAWSDataExportsFocusIsRead`, `TestGCPBillingExportFocusIsRead`,
    `TestAFocus10FileIsReadAsWell`, `TestTheCloudFocusReadersAreBuiltAndAskForAFolder`,
    `TestEveryChargeCategoryLandsAndAPurchaseIsNeverUsage`,
    `TestANegativeBilledCostIsKeptNotRefused`,
    `TestARowLongerThanADayLandsWholeOnItsFirstDay`,
    `TestCloudFocusMoneyIsNeverFloatAndRoundsOnce`,
    `TestTheTeamComesFromAConfigurableTagKey`, `TestCloudFocusReimportConverges`,
    `TestARevisedFileReplacesItsOwnEarlierVersion`,
    `TestARefusedRevisionKeepsTheEarlierVersion`,
    `TestCloudFocusRefusesToMixWithTheGeneratedEstate`,
    `TestAFailedJournalLineRollsTheWholeCloudImportBack`,
    `TestCloudFocusTestWritesNothing`, `TestCloudFocusReadsANestedSyncedFolderAndIgnoresLinks`,
    `TestCloudFocusHostileInput` (eight missing columns, a duplicate header,
    EUR, an empty currency, a bad timestamp, an end before the start, a
    five-year period, a year nobody billed, a cost of `abc`, `NaN`, `1,000.00`,
    over a billion and `1E400`, a category outside the five and in the wrong
    case, a ChargeClass of Refund, another provider's rows, an empty service,
    three kinds of bad Tags, a 70 KB tags cell, a 2 KB service name, too many
    and too few fields, an unterminated quote, a byte order mark, CRLF with a
    quoted comma and newline, a truncated gzip, a file that is not gzip, an
    empty and a missing folder, a good file beside a bad one, a good row
    beside a bad one, a file that fails part way), `TestARefusalListIsBounded`,
    `TestARefusalListIsBoundedAtItsSource`, `TestRefusalsAcrossManyFilesAreBoundedToo`,
    `TestAGzipBombIsRefusedByName`
    (57 KB packed, 15 MB unpacked), `TestAFileOverTheByteCapIsRefusedBeforeItIsOpened`,
    `TestACapSettingThatIsNotANumberIsRefused`,
    `TestARecordWithNoEndIsRefusedBeforeItFillsMemory`,
    `TestACloudFocusFileOverAHundredMegabytesStaysBounded` (120 MB, live heap
    measured), `TestTheTagCellShapes`, `TestFocusDecimalsInENotation`,
    `TestAnAmountThatOverflowsTheSumIsRefusedWhole`,
    `TestAFolderWhoseFilesTogetherOverflowRefusesTheLaterFile`,
    `TestCloudFocusSettings`, `TestTheSameBytesTwiceAreOneFileAndTwoFilesOnOneDayAdd`,
    `TestADryRunNamesWhatWouldBeRefused` in `internal/connectors`;
    `TestAnAWSExportReachesTheConsoleThroughTheConnectorPage` in
    `internal/web`. Twenty-one `fail` cases and one `pass` case in
    `scripts/gates-have-teeth.sh`, each planting one fault: a negative cost
    refused, a Purchase filed as Usage, each row rounded before the sum, the
    provenance dropped, a revised file's old rows kept, a refused file not
    rolled back, the gzip cap and the record cap lifted, a symlink followed,
    the generated estate mixed in, the refusal list unbounded at the file and
    at the sentence, a long row landing on its last day, the span limit lifted,
    a long row not counted, another provider's rows read, E notation refused,
    the tag key matched case-sensitively, a copied file counted twice, Test
    demanding an optional setting, and the connector page dropping the
    replace-generated box; the `pass` case rewords a refusal.)*
68. **A customer unit's spend is in the showback, one row per unit a person
    has ruled on, and a unit rule is a stamp.** costcrew#74, measured on the
    appliance proving run of 2026-09-17: the FOCUS reader writes a row's
    `x_unit` as the charge's `Team`, so a box's AI spend arrives labelled
    `aws`, `gcp`, `finops`, and nothing allocated by it. `/export/showback.csv`
    walked `world.Teams`, the generated estate's ten teams, and nothing else,
    so a console that held only real rows (the state `-replace-generated`
    leaves it in) exported a file with a header and no rows for a bill of
    several dollars; `/chargeback` already listed the units, so the two pages
    disagreed about the same period. @measured `go test ./internal/web -run
    TestTheShowbackCarriesOneRowPerUnitOnlyAfterTheOwnersStamp` 2026-10-07,
    against the code before this change: `before any stamp the showback is [],
    want one (unruled units) row of 3.08`, an import worked by hand to 3.08.

    `allocation.rule` gained a second target shape, `{"unit", "business_unit"}`
    beside invariant 35's `{"rule_id", "method", "share"}`: the unit as the
    reader wrote it, and the business unit its spend is charged back under.
    `crew.ParseUnitTarget` and `crew.UnitRuleRefusal` are the one place that
    says what a well-formed one is, asked twice: by
    `crew.ValidateAndSaveOptions` when the chargeback analyst writes the
    proposal (so a proposal that could never be stamped is returned to the
    analyst, not carried to an owner), and by `finops.applyUnitRule` when it
    is stamped. A target is refused for: a field of the rule-id shape beside
    `unit`, or any field nothing reads; a unit or business unit that is empty,
    padded, over its bound (128 and 80 bytes), not valid text, carries a
    control, format (zero-width, text-direction) or line-separating character,
    or begins with `=`, `+`, `-` or `@` (a spreadsheet opens it as a formula);
    a unit for which no charge row written by the TokenFuse reader
    (`provenance='tokenfuse-focus'`) exists, a generated row not counting; and
    a unit whose name is a roster team's, which the showback already gives to
    the roster team's own row. A unit name is text out of somebody else's file
    and travels on into a CSV and a statement, which is why the names are held
    this tightly.

    `finops.applyUnitRule` is the only writer of `unit_rules` and is reached
    only from `applySideEffect`, so only from `ApplyAs`: a stamp. Saving a
    proposal writes no rule, and the supervisor carries an `allocation.rule` to
    its owner at any figure (`crew.SupervisorMaySelect` answers false for an
    owner-owned class, invariant 53); the owner's, or an admin's with a reason
    (invariant 58), is the only stamp. A second stamp on one unit replaces the
    rule's business unit and its stamper rather than adding a second rule.

    `finops.Showback` is what the export writes: the roster's teams in roster
    order, exactly what the file always carried, then one row per unit a rule
    covers, by name, under the business unit the rule names, then, only when
    some unit has no rule, ONE `(unruled units)` row holding the spend of all
    of them. A unit without a rule is therefore never dropped and never printed
    under a name nobody has decided to tell a team; the rows plus
    `Allocation.Unallocated` are the whole bill, which is the property a
    showback is judged by. `/chargeback` gained a "Customer units" panel
    (today's figure and the business unit, or "no rule yet", per unit; absent
    on an estate with none), and the chargeback analyst's close pack a
    "Customer units" section naming each unit, what it was charged, and the
    shape a proposal is written in, so the analyst can learn the unit names
    from its own packet.

    What this does not do: it does not change how a unit's spend is allocated
    (a unit's own rows are direct cost on desk `ai`; a TokenFuse row with no
    `x_unit` is still a shared "Usage" pot that no seeded rule names, so it
    stays unallocated); the showback is read from the live allocation, as it
    always was, not from the frozen period, so it agrees with a closed period
    only until something moves; `/team/{name}` still answers 404 for a unit,
    so the unit names the chargeback page links to have no page behind them;
    and a name the TokenFuse reader accepted that this gate refuses (a unit
    with a control character in it) can be charged and never ruled on, and
    stays inside `(unruled units)`.
    *(gate: `TestAfterTheStampsTheShowbackHasOneRowPerUnitAndBalancesToTheCent`,
    `TestBeforeAnyRuleTheUnitsAreOneVisibleUnruledRowAndTheFileBalances`,
    `TestOnlyTheRuledUnitGetsItsOwnRowAndTheRestStaysVisibleInOne`,
    `TestUnitsListsEveryUnitWithItsRuleOrTheLackOfOne`,
    `TestUnitRowsSitBesideTheFixturesTeamsWithoutMovingThem`,
    `TestTheImportIsWhatTheFixtureSaysItIs` (the hand-worked 1.24, 1.84 and
    3.08 the others balance against) for the showback;
    `TestAUnitRuleIsAppliedByAStampAndRecordsWhoStampedIt`,
    `TestAStampOnADifferentBusinessUnitReplacesTheRuleRatherThanAddingASecond`,
    `TestAUnitRuleForAUnitWithNoRowsIsRefusedAndTheOptionStaysOpen`,
    `TestAUnitRuleOnRowsTheTokenFuseReaderDidNotWriteIsRefused`,
    `TestAUnitRuleForARosterTeamIsRefused`,
    `TestATargetNamingBothAUnitAndARuleIsRefusedAtApplyToo` for the stamp;
    `TestTheSupervisorNeverAppliesAUnitRule`, `TestSavingAUnitRuleProposalWritesNoRule`,
    `TestAProposalForAUnitWithNoRowsIsRefusedWhenItIsWritten` (`internal/finops`)
    and `TestOnlyTheOwnerOrAnAdminCanStampAUnitRule` (`internal/web`: an
    operator who is not the owner, a viewer and a request without a valid
    token each write no rule, and the owner's own stamp, last, writes one) for
    "no rule without a stamp"; `TestUnitRuleTargetHostileInputs` (31 shapes),
    `TestUnitRuleTargetBoundariesAreAccepted`,
    `TestAUnitRuleTargetIsCarriedOnTheOptionVerbatim`,
    `TestTheRuleIdShapeIsNotMistakenForAUnitTarget` (`internal/crew`) for the
    target; `TestTheShowbackCarriesOneRowPerUnitOnlyAfterTheOwnersStamp` (the
    whole path through the routes: import, an empty-of-units file before the
    stamp, the owner's POST, the close, the file and the page),
    `TestAnUnstampedUnitIsNamedAsUnruledOnTheChargebackPage`,
    `TestAHostileUnitNameNeverReachesTheShowbackFileOrTheMarkup`,
    `TestTheGeneratedEstatesShowbackIsUntouchedByUnits` (`internal/web`) and
    `TestClosePackSectionNamesAUnitWithNoRuleAndTheShapeOfAProposal`,
    `TestClosePackSectionNamesTheBusinessUnitOfARuledUnit`,
    `TestClosePackSectionSaysNothingOfUnitsOnTheGeneratedEstate`
    (`internal/deliver`) for the pages and the packet. The generated estate's
    surface was held by fetching eleven pages and exports from a build of
    `origin/main` and from this change, each on a fresh install: ten byte for
    byte identical but for the per-install token (both chargeback views, the
    allocation and teams pages, results, three showback periods, the
    allocation and ledger exports), the eleventh, `/kpis`, differing in the one
    line invariant 69 changes on purpose. The full `tools/parity` crawl was
    started and not finished, so this is a targeted comparison and not that
    gate. `TestTheSupervisorNeverAppliesAUnitRule` passes on the code before
    this change as well, because nothing could apply a unit rule then
    (`TestSavingAUnitRuleProposalWritesNoRule` was red there only because the
    proposal was refused); what makes them gates is the
    `gates-have-teeth.sh` case that lets the supervisor select an owner-owned
    class and requires the first to go red.
    `scripts/gates-have-teeth.sh` plants fourteen faults and two harmless
    edits: the showback dropping the ruled units, the unruled spend vanishing,
    an unruled unit's name printed in its row, the export emptied at the
    route, the chargeback page and the close pack no longer naming the units,
    a rule applied for a unit with no rows, for rows a reader did not write,
    for a roster team's name, a proposal for a unit with no rows reaching the
    owner, a formula-looking name accepted, the supervisor applying an
    `allocation.rule`, any operator stamping another owner's rule, and a
    reworded refusal and a reworded sentence on the units panel as the `pass`
    cases.)*

69. **The crew-cost KPI and the Results page state one figure of money found,
    and it is signed.** `TestADropInSpendIsNotMoneyFound` fixed the Results
    page's sum from `ABS(excess_cents)` to a signed one, because a finding
    whose spend fell is a real finding and not money anybody recovered; the
    crew-cost KPI (`internal/finops/kpi.go`), two screens away, kept its own
    copy of the absolute sum, in the one KPI whose target is "less than it
    finds". On the fixture's crew cost, an up finding a little under it and a
    drop of 100.00 gave a verdict of "meets" when the signed figure said it
    did not. `finops.FoundMonthly` is the one definition, called by `Compute`
    (Results) and by `KPIs`, so a third reader of the figure has somewhere to
    call and no reason to write the query a third time.
    *(gate: `TestTheCrewCostKPIDoesNotCountADropAsMoneyFound` (the fixture is
    built so the two definitions give different VERDICTS, not only different
    numbers: it checks the figure in the note, the return, and `Meets`),
    `TestResultsAndTheCrewCostKPIAgreeOnMoneyFound`; the existing
    `TestADropInSpendIsNotMoneyFound` still holds the Results side.
    `scripts/gates-have-teeth.sh`'s `money found: the crew-cost KPI sums the
    absolute excess again` case puts the absolute query back into `KPIs`.)*

70. **A model is sent only what the installation's `-prompt-data` setting
    allows, and the setting is a closed vocabulary.** Measured 2026-10-07,
    what left this process for a model: team names, service names, money,
    agent ids (`ResourceId`, `agent://...`), invoice ids, vendor and product
    names, commitment ids, resource ids, console usernames (in the fate of an
    option: "applied by X", "refused by X: reason", "closed by X"), past
    deliverable bodies and the goal an operator typed. There was no redaction
    anywhere. One setting per installation, `-prompt-data` on the console and
    on the runner and `COSTCREW_PROMPT_DATA` as its twin, now decides:
    `masked` (the default since invariant 110), `full` (today's text byte
    for byte, asked for by name) or `aggregates`. `deliver.ParsePromptData` accepts exactly those three words
    and refuses everything else, an empty value and a capital letter included,
    and both `main`s call `deliver.ConfigurePromptData` before a store is
    opened, a bus is opened or anything is priced, so a misspelling cannot
    fall back to sending more than was asked for. The policy is process-wide
    (`deliver.ActivePolicy`) and read where the text is built, because the
    prompt is built in the runner, the bench and the console's plan-ask, two
    of them in packages this change did not edit, and a mode threaded through
    every signature is a mode some caller forgets to pass and so sends in full.

    Under `masked` every identifier is replaced before the packet is cut to
    its 12 KiB cap (so the cap is a bound on what is sent): teams, desks,
    services, agents, people, invoices, vendors, products, commitments,
    resources, models and run ids, from a list read from the store
    (`deliver.sources`, 68 columns), not from the text, so a name is
    masked in whatever section prints it. Money, dates, counts and ratios stay.
    Text a person or a model typed is not scrubbed, because a scrub only knows
    the names the store holds: it is left out, with `deliver.WithheldFreeText`
    or `deliver.WithheldLabel` standing in. That is past deliverable bodies and
    option summaries, refusal reasons and the other reasons an option carries,
    driver labels (in the anomaly, the drivers section, the forecast's basis
    sentence and its driver lines, and the `drivers` tool), the goal of a task
    and of a sprint plan, a plan item's `why`, and a mission somebody typed
    when hiring (a mission that is the role family's own sentence is the same
    in every installation and goes as it is). The tools that take SQL the model
    wrote (`charges_query`, `ai_calls_query`) are not offered and a call to one
    is answered with the reason and not run: `@claude` 2026-10-07, the safer of
    the two ways of handling them, because a statement can select any name in
    a column or cut one in two (`substr`), and no scrub of the result can be
    trusted to recognise half a name. The tool schemas' examples ("the desk,
    e.g. aws") are names too, and are masked in the rendering.

    Under `aggregates` nothing at the level of a row is sent: per-desk and
    per-team totals, variances, KPIs, series sums (the 28 days before, the
    day, the 7 after, as three sums), and team and desk names masked as above.
    An anomaly gives its amount, baseline, excess, z and day and no service,
    driver or cause. Drivers, the last posted explanation, the analyst's own
    history, recommendations, renewals, per-commitment lines, per-agent and
    per-model AI spend, unit economics and invoice lines are not sent, no
    person is named (`showback` leaves out who closed the period), a plan
    item is a number, a desk and a budget, the roster is a count, and the only
    tools offered are the ones that answer in totals (`team_month` without its
    top services, `budgets`, `variance`, `kpis`, `maturity`, `allocation`,
    `showback`). A tool nobody has decided about is not offered by either
    restricting mode.

    Whatever the mode, the prompt states it in one line
    (`Policy.ModeLine`, "Prompt data policy: masked."), once, and the
    `tool_call` events (a model call and a tool dispatch alike) and the
    `crew_ran` summary carry it as `prompt_data`, on the bus and, for
    `crew_ran`, in the journal; a bus nobody told reads as `full`.

    What this does not do. It masks the names this installation's store
    holds and nothing it was never told. The working analyst keeps its own
    name, role, brief and job description (its name already says which desk it
    is on, and the job description is the same words in every installation,
    several of which are also the names of analysts: `renewals`,
    `commitments`, `governance`). The FOCUS charge categories (`Usage`,
    `Purchase`, `Tax`, `Credit`, `Adjustment`) are never masked even when a
    service shares one. A name shorter than two characters, a bare number
    shorter than three digits and the words `supervisor`, `unclaimed`,
    `management` and `owner` are never masked. An amount is real, and an amount
    can identify. The gateway still receives the working analyst's real agent
    id in its metering headers, because that is what it meters. `tools/bench`
    has no flag and sends what it always sent. The console's plan-ask is held
    by the console's own setting, taken from the process default.
    *(gate: `TestNoRealIdentifierLeavesInMaskedOrAggregatesPackets`
    (`internal/deliver`: every packet section for every analyst of a populated
    installation, both restricting modes, no identifier, free-text value,
    marker or secret in the output, byte for byte, and the packet inside its
    cap) and `TestNoRealIdentifierLeavesInAnyToolResult` (`tools/run`: every
    tool in every mode, called the way a model would call it, with the
    offered tools required to answer). Both check against
    `internal/promptfixture`, which walks the SCHEMA and counts every text
    column an identifier unless `promptfixture.Classes` names it as something
    else, and `TestEveryTextColumnIsClassified` fails on a column nobody has
    classified, so a new column cannot add a name the masker was never told;
    `TestTheFixtureExercisesEverySectionInFullMode`,
    `TestTheLeakCheckSeesAFullModePacket` and the full-mode half of the tool
    gate hold the opposite direction, that the fixture reaches every section
    and the checker is not blind. `TestWhatReachesTheModelOverTheWireLeaksNoIdentifierAndTheDraftComesBackNamed`
    records every request a fake model receives from `execute()` and checks
    the packet, the tool schemas and every tool result in them.
    `TestFreeTextIsWithheldUnderMaskedAndAggregates`,
    `TestAggregatesCarryNoRowLevelSections`,
    `TestMaskedPacketsKeepEverySectionHeaderTheirModeSends`,
    `TestMaskedPacketKeepsMoneyDatesAndCounts`,
    `TestTheOperatorsGoalAndATaskGoalAreWithheldUnderMaskedAndAggregates`,
    `TestThePromptMasksTheTaskTitleAndKeepsTheDateAndTheAnalystsOwnPersona`,
    `TestOnlyTheRoleFamilysOwnBriefIsSentUnderMasked`,
    `TestThePlanPacketLeaksNoIdentifierOrGoalUnderMaskedAndAggregates` hold
    the sections; `TestFullModeBuildsTheSamePacketItAlwaysDid` holds `full`
    against `internal/deliver/testdata/packet-full.golden`, written from the
    code on `main` before the policy existed; `TestPromptDataIsAClosedVocabulary`,
    `TestThePromptDataEnvironmentVariableBacksTheFlagDefault`,
    `TestConfiguringATypoLeavesTheActivePolicyAlone`,
    `TestAMisspeltPromptDataFlagRefusesToStartTheRunner` and
    `TestAMisspeltPromptDataFlagRefusesToStartTheConsole` hold the closed
    vocabulary; `TestSQLToolsAreNotOfferedUnderMaskedOrAggregates`,
    `TestEveryToolHasAPolicyDecision` and
    `TestAMaskedCatalogueStaysInsideItsPricedBound` hold the catalogue;
    `TestThePromptSaysWhichModeItWasBuiltUnder` and
    `TestTheModeIsOnTheToolCallEventsAndTheCrewRanSummary` hold the statement
    of the mode. `scripts/gates-have-teeth.sh` plants, for each of these, the
    fault it exists for (a source of names dropped, the mask removed, a body or
    a driver label sent, a service sent under aggregates, the SQL tools
    offered, a tool result unmasked, a misspelling accepted, a mode missing
    from an event, a column added to the schema) and two changes that are not
    faults.)*

    The customer units of costcrew#74 reached this branch after it was written:
    the close pack lists each unit and the business unit a person gave it, and
    `unit_rules` was a table nobody had classified, which
    `TestEveryTextColumnIsClassified` refused by name. Its `unit`,
    `business_unit` and `decided_by` are sources of names to mask (a unit is
    already an `ai_calls.team` value), the fixture plants a ruled and an
    unruled unit in the closed period so the close pack's "Customer units"
    section is one of the headers the gate requires, and the case `prompt data:
    a business unit a person named is left out of the list of names to mask`
    plants the leak, red on "Northwind Retail Division"
    (unit_rules.business_unit) before the source was added.

71. **A pseudonym is stable, readable, private to the installation and
    reversible, and an answer is put back into real names exactly once.** A
    token is `kind-` and the first four or more hex digits of an
    HMAC-SHA256 over the kind and the name, keyed with 32 random bytes kept
    in the data directory as `prompt-data.key`, mode 0600, made on the first
    start in a restricting mode by writing a complete file under another name
    and linking it into place, so two processes starting together share one
    key and neither reads half of the other's. It is made before the store is
    opened, so a data directory that does not exist yet is made 0700, the
    store's rule (invariant 63), and one that exists is left as it is; the
    default `-data` is the working directory, which is somebody's repository,
    so `.gitignore` names the key and the name it is written under first. The same key gives the same
    token on every start; a different key gives different ones; a name is the
    same token in every packet, every tool result and every round of a task,
    including after the store has changed (`Policy.fwd` remembers every token
    it handed out). Four digits hold 65,536 values, so on a large installation
    two names will land on one prefix: the second is given a longer token, and
    a token once handed out is never handed to a different name
    (`TestTokensNeverCollideEvenWhenThereAreMoreNamesThanFourHexDigitsHold`,
    20,000 names). A key file others can read is refused (anyone who has read
    it can test a guessed name against the tokens), and so is one that is not
    64 hex digits, rather than replaced, which would change every pseudonym.
    Matching is by whole name, longest first, and a name beside a hyphen, an
    underscore or a dash is the name while a name glued to a letter ("laws"
    holds "aws") is not; a bare number is not masked where it is part of an
    amount ("1,042.50", "1042.50").

    The model answers in tokens, and `Policy.Reidentify` puts the names back
    wherever it wrote a token this policy handed out. A token it invented, or
    one with a hex digit too many or a letter glued on, is left as written.
    It happens in exactly two places and never twice, because a team that is
    named like a token would be turned into another team by a second pass:
    `deliver.Call`, the one door every answer comes back through (the
    runner's bedrock path, the bench, the console's plan-ask, where
    `crew.ValidatePlanAnswer` checks the assignee against the real roster),
    and `runToolLoop`'s two loops, which do not go through `Call`; the draft
    is therefore named before `saveDraft` and before its options are parsed.
    The tokens the model writes into a tool call's arguments are put back
    before the tool is validated or run, by decoding the JSON, rewriting the
    strings and encoding it again, never by replacing inside the text: a real
    name that carries a quote and the text of another argument
    (`ml","period":"2099-01`) would otherwise close the string it sits in and
    write an argument of its own, so the data would choose what the call asks
    for. A tool's error text is masked like its result, because it repeats
    what it was asked for.
    *(gate: `TestTheKeyLivesInTheDataDirWithMode0600`,
    `TestFullModeNeedsNoKeyAndWritesNone`, `TestACorruptKeyFileRefusesRatherThanRotating`,
    `TestAKeyFileOthersCanReadIsRefused`, `TestTwoStartsAtOnceShareOneKey`,
    `TestADataDirectoryTheKeyCreatesIsPrivateAndAnExistingOneIsLeftAlone`,
    `TestThePseudonymKeyCannotBeCommitted`,
    `TestTheSameKeyGivesTheSameTokensAcrossRunsAndAnotherKeyDoesNot`,
    `TestATokenIsReadableAndShaped`, `TestTheSameNameIsTheSameTokenInEveryRoundAndEveryText`,
    `TestTokensNeverCollideEvenWhenThereAreMoreNamesThanFourHexDigitsHold`,
    `TestMaskingMatchesWholeNamesOnly`, `TestTheLongestNameWins`,
    `TestAnInvoiceNumberDoesNotEatAnAmount`,
    `TestTheWorkingAnalystKeepsItsOwnNameAndNothingInsideItIsMasked`,
    `TestTinyAndEmptyValuesAreNeverMasked`,
    `TestReidentifyBringsBackExactlyTheNamesThatWereMasked`,
    `TestATokenTheModelInventedStaysAsWritten`,
    `TestReidentifyFindsATokenInsideMarkdownAndPunctuation`,
    `TestFullModeReidentifiesNothing`, `TestCallHandsBackTheAnswerWithItsRealNames`,
    `TestCallInFullModeReturnsTheAnswerUntouched`,
    `TestAPlanAnswerNamingTokensIsAcceptedOnlyOnceItIsReidentified`,
    `TestReidentifyingAHostileAnswerNeitherPanicsNorGrows`,
    `TestANameShapedLikeATokenSurvivesTheRoundTrip`,
    `TestMaskingHostileDataNeitherPanicsNorHidesTheRestOfTheText`,
    `TestANameStoredWithSpacesRoundItIsStillMasked`,
    `TestAnUnreadableStoreSendsNothingRatherThanAnUnmaskedText`,
    `TestAPolicyIsSafeAndConsistentWhenManyTasksUseItAtOnce` (the last is the
    one to run with `-race`; CI does not run `internal/deliver` under it)
    (`internal/deliver`); `TestAMaskedToolResultIsTheFullResultWithItsNamesMasked`,
    `TestATokenTheModelInventedFindsNothingAndIsNotAnError`,
    `TestAToolErrorThatEchoesANameIsMasked`, `TestPuttingANameBackCannotWriteArgumentsOfItsOwn`,
    `TestArgumentsThatAreNotJSONAreLeftForTheValidatorToRefuse`,
    `TestANumberAndAnArrayInTheArgumentsSurviveBeingRewritten` and
    `TestMaskingTheCatalogueOnlyChangesItsExamples` (`tools/run`). Teeth cases
    plant a name that gets a new token every time, two names given one token,
    a key made readable, a key check removed, an answer returned in tokens,
    a draft saved in tokens, tokens not put back into a tool call, and a name
    spliced into the text of one.)*

72. **A call on the local engine reaches an address the operator typed, or the
    OpenAI-shaped gateway in front of it, or nothing.** The local engine runs
    the crew on a model the organisation hosts itself (Ollama, vLLM, LM Studio,
    the llama.cpp server: anything that answers `POST /v1/chat/completions`),
    for an organisation that may not send billing data outside its perimeter.
    So the one thing that must hold is where a call goes, and it has three
    answers and no fourth. With no gateway configured, to `-model-url`
    (`COSTCREW_MODEL_URL`), as `<base>/chat/completions`. With `-gateway-openai`
    configured, to that gateway's `/v1/chat/completions`, metered like an
    openrouter call (invariant 54), whose upstream is then the operator's
    server, and the charge is what it settled (invariant 51). With any gateway
    configured and none that fronts the OpenAI wire, refused before a request:
    `Gateway.RouteFor("local")` answers `ErrNoGatewayRoute` for `-gateway`
    alone, the existing rule of invariant 54 applied to a new engine and not a
    new rule, and the operator's server is not the fallback. No vendor host is
    reachable from the route: `local.go` in `internal/deliver` names none, and
    a test reads it for the ones that exist.

    The address is validated before the store opens, by the validator the
    gateway flags use plus three refusals (`deliver.NormalizeModelURL`):
    credentials in the URL, a query string, a fragment. A password in a URL
    ends up in every message that names it, so the refusal does not repeat the
    value it refused. The optional key (`COSTCREW_MODEL_KEY`) is read at the
    moment of use, sent as a bearer token and put nowhere: no flag, no field,
    no message. A server that is down is one line naming its URL
    (`deliver.ReachError`), not the stack of wrappers around "connection
    refused", and a direct run probes once before the first task
    (`ProbeModelServer`, after the money preflight) so that a missing server
    stops the run instead of blocking every task one by one.

    The local engine is not a copy of the openrouter one: both speak the OpenAI
    wire through ONE round (`openAIRound`), one request builder
    (`openAIRoundRequest`), one tool loop (`openAIToolLoop`) and one endpoint
    function (`deliver.OpenAIEndpoint`), parameterised by the engine, and the
    three things that differ by engine are named where they differ: where the
    call goes, whose key it carries, and what is counted when the server
    reports no usage. `openRouterRound` and `openRouterRoundRequest` stay as
    one-line wrappers so no caller or test changed.

    What this does not do: it does not check what is behind `-model-url`, so a
    server that forwards to a vendor is the operator's setup and not something
    this binary can see; it speaks no TLS client certificates; the console's
    supervisor planning call (`internal/web`) and `tools/bench -live` do not
    run on the local engine yet and are refused as unpriced, because only the
    runner configures the operator's model and price.
    *(gate: `TestRouteForLocalFollowsTheOpenAIGatewayOrRefuses`,
    `TestTheLocalEndpointIsTheOperatorsOwnAddress`,
    `TestTheLocalEngineIsNeverSentDirectBehindAGatewaysBack`,
    `TestACallToTheLocalEngineThroughTheOpenAIGatewayIsMetered`,
    `TestALocalGatewayCallWithNoRunIDIsRefusedBeforeTheRequest`,
    `TestA402FromTheLocalGatewayIsARefusalAndFromTheServerIsNot`,
    `TestNoVendorHostAppearsInTheLocalRoute`, `TestNormalizeModelURL`,
    `TestACallToTheLocalEngineGoesToTheOperatorsServerWithNoKey`,
    `TestTheOptionalModelKeyIsSentAsABearerTokenAndNeverEchoed`,
    `TestAnUnreachableServerIsOneLineNamingItsURL`, `TestProbeModelServer`,
    `TestTheLocalCallSurvivesHostileResponses` (`internal/deliver`);
    `TestBothOpenAIEnginesSendTheSameRequestShape`,
    `TestALocalTaskRunsTheToolLoopAndIsChargedAtTheOperatorsPrice`,
    `TestALocalTaskWithOnlyAnAnthropicGatewayIsRefusedAndNothingIsCalled`,
    `TestALocalTaskThroughTheOpenAIGatewayIsChargedItsSettlement`,
    `TestA402FromTheGatewayInFrontOfTheLocalModelStopsTheRun`,
    `TestAnUnreachableLocalServerStopsTheRunAtStartWithOneLine`,
    `TestAServerThatGoesAwayMidRunIsOneLineFromTheRound`,
    `TestALocalTaskWithNoServerAndNoGatewayIsRefusedAtStart`,
    `TestTheModelKeyIsNeverPrintedOrReturned`,
    `TestAHostileLocalResponseFailsOneTaskWithABoundedMessage`,
    `TestThePriceBasisOfALocalCallIsLocalWhateverTheGatewaySaid`,
    `TestARunWithABadModelURLFailsBeforeTheStoreIsOpened` (`tools/run`).
    Nine `fail` cases and two `pass` cases in `gates-have-teeth.sh`, among
    them the two that matter most: a gateway that does not front the wire
    still letting a local call through, and the direct route being a vendor's
    host.)*

73. **A run on the local engine is bounded in tokens when money cannot bound
    it, and a round the server did not measure is counted at its worst case.**
    Every guard in the runner is counted in money, and a model on the
    organisation's own hardware has no vendor price. The operator may price it
    (`-local-price-in`, `-local-price-out`, USD per million tokens, read
    through `engines.ConfigureLocal`, refused when negative, NaN or infinite),
    and at the default of 0 the reservation is 0, which refuses nothing: a run
    on a zero-priced engine would be bounded by nothing at all. So the unit
    changes. `-max-run-tokens` is a ceiling on the tokens a live run may use,
    over every task, reserved before each task by the same arithmetic as the
    money bound (`reservedWorstTokens`: the loop's rounds times the prompt, the
    tool catalogue and the output cap), held while the call is in flight,
    settled at what the rounds actually counted even above the reservation, and
    returned in full, money included, when it refuses (`runBudget.reserveTokens`
    and `settleTokens`). The refusals come before the first call, in the order
    the numbers can be known (`localPreflight`): a local task with no server to
    call; a task on the local engine at a price of 0 with no token ceiling,
    which is the one that closes the hole; the worst case of the whole run in
    tokens over the ceiling (equal is accepted). A price on either side is
    enough to make every call reserve something, so only 0 and 0 needs the
    token ceiling. The dry run says how many local tasks money cannot bound.

    A server that omits its `usage` block, or sends zeros, must not make a
    round free (`deliver.CountLocalUsage`, used by the single-shot call and by
    every round of the loop): it is counted as the request's bytes in, the
    one-token-per-byte bound `Tokens` already uses, and the whole output cap
    out, charged at the operator's price, and the runner prints that the
    server reported nothing. Negative numbers a server sends are read as zero,
    never as a subtraction from a ceiling. The local engine's model is the
    operator's: `-model-name`, with no list in the catalogue, and a task on it
    with none is refused for want of it and not for a missing price.
    `engines.Metered("local")` is true although no vendor bills anything,
    because Metered decides whether the estimator bounds a call or waves it
    through. A gateway's settlement, when there is one, is still the charge
    (invariant 51), and the bus records `price_basis` as `local` on every local
    call whatever the gateway said, so the evidence says no vendor price was
    involved (`priceBasis`).

    What this does not do: the conversation grows from round to round, so a
    task's real count can pass its reservation (the money bound has the same
    limit, invariant 44), and the next task is checked against the real count;
    the token ceiling is not shared between two invocations of the runner; and
    the price is the operator's number, which this console cannot check.
    Invariant 84 adds one floor to the count a server reports, on later
    rounds of the tool loop only, and names what it leaves uncounted.
    *(gate: `TestALocalRunAtPriceZeroIsRefusedAtStartWithoutATokenCeiling`,
    `TestALocalRunAtPriceZeroRunsOnceItHasATokenCeiling`,
    `TestTokenReservationsAreHeldWhileInFlight`,
    `TestTheTokenCeilingRefusesTheNextTaskOnceTheLastOneUsedIt`,
    `TestTheWholeRunsWorstCaseOverTheTokenCeilingIsRefusedBeforeAnyCall`,
    `TestReservedWorstTokensCountsTheLoopThePromptTheCatalogueAndTheCap`,
    `TestAPricedLocalRunNeedsNoTokenCeilingAndMoneyBoundsIt`,
    `TestALocalServerThatReportsNoUsageIsCountedAtTheWorstCaseNotZero`,
    `TestEveryUnreportedRoundOfALoopIsCounted`,
    `TestALocalTaskIsPricedByTheOperatorsModelAndPrice`,
    `TestTheDryRunSaysWhichLocalTasksMoneyCannotBound`,
    `TestTheLocalOptionsAreValidatedBeforeAnythingElse`,
    `TestTheToolCatalogueBoundCoversTheLocalEngine` (`tools/run`);
    `TestAServerThatReportsNoUsageIsCountedAtTheWorstCase`,
    `TestCountLocalUsage`, `TestTheLocalEngineLoopsAndSendsTheOpenAICatalogue`
    (`internal/deliver`); `TestTheLocalEngineIsKnownAndReadsAsMetered`,
    `TestAnUnconfiguredLocalEngineHasNoPrice`,
    `TestTheLocalEngineIsPricedByTheOperatorForAnyModelName`,
    `TestConfigureLocalRefusesAPriceThatIsNotAPrice` (`internal/engines`).
    Twelve `fail` cases and one `pass` case in `gates-have-teeth.sh`. One of
    them was first toothless and is why a test fixture now carries a nonzero
    money reservation: at 0 a refusal that forgot to give the money back
    leaked nothing visible.)*

74. **Sign-in through the organisation's identity provider believes nothing it
    has not checked, and the provider decides access at every sign-in.** Until
    now every account was local (scrypt, invariants 61 and 62), so
    multi-factor authentication and offboarding were the console's problem and
    it had neither: a person who left the organisation kept a working password
    here until somebody remembered to remove it. `-oidc-issuer` (with
    `-oidc-client-id`, `-oidc-redirect-url`, `-oidc-roles` and the client
    secret from `COSTCREW_OIDC_CLIENT_SECRET` or `-oidc-client-secret-file`,
    every flag with a `COSTCREW_OIDC_*` twin) turns on the authorization code
    flow with PKCE (S256), a state and a nonce, in `internal/sso`, on
    `github.com/coreos/go-oidc/v3` and `golang.org/x/oauth2`. Off by default,
    and a configuration that is partly there refuses to start (`sso.Load`).

    What is checked, and where. go-oidc checks the ID token's signature
    against the issuer's JWKS, `iss`, `aud` and `exp`, and refuses a discovery
    document that names another issuer. It leaves the rest to the caller, and
    `sso.Provider.Finish` does it: the nonce (present and equal to the one
    sent, constant-time), `iat` (present, at most `MaxClockSkew`, two minutes,
    in the future, and not from before this sign-in began), `azp` (required
    to be this client when the token has more than one audience, and when it
    is present at all), and a subject. The state is stored only as its
    SHA-256, is spent by the first redirect that names it (`DELETE ...
    RETURNING`), lapses after `PendingLifetime` (ten minutes), and must equal
    the state cookie of the browser presenting it, so a redirect captured from
    one browser cannot be finished in another (a login CSRF), and a state
    presented by the wrong browser is burned rather than left for the right
    one. The person is shown one of two fixed sentences, never what the
    provider said; the reason goes to the journal (`external_sign_in_failed`)
    with no token, code, nonce, verifier or secret in it, cut to 512 bytes and
    stripped of control characters, because go-oidc puts the body of a failed
    discovery response into its error. The discovered authorization endpoint,
    where the browser is sent, must be https or loopback like the issuer. The client secret is
    an `sso.Secret`, which prints as `[redacted]` under every verb, and has no
    flag, because a flag is visible in the process list.

    What the provider decides (`auth.SignInExternal`). An identity is
    (issuer, subject), never a name or an email: the claim named by
    `-oidc-username-claim` (default `email`) only names the account the first
    time. A value of the claim named by `-oidc-roles-claim` (default `groups`)
    maps to viewer, operator or admin through `-oidc-roles`
    (`value=role;value=role`, split at the last `=` so an LDAP distinguished
    name works); several matches take the highest; **no match is no access,
    never a default role**, and no account is created. The first sign-in
    creates the account at the mapped role, with no usable password. Every
    later one sets the role to what the mapping says now, up or down, and the
    role lives on the account, so a session already open carries the new one.
    A sign-in whose claim no longer maps ends every session the account
    holds. An identity whose name is already held by another account (a local
    one, or another subject's) is refused: linking by name would let whoever
    controls a name at the provider become the local admin of the same name.

    Two neighbours this touches. The console's Content-Security-Policy says
    `form-action 'self'` (costcrew#97), and a browser applies form-action to
    the redirect after a form submission, so the way to the provider is a link
    to `GET /login/oidc`, which answers the redirect itself; every form on the
    page still posts here. And invariant 64's egress gate now names two doors
    rather than one: `internal/sso` may build outbound requests, in
    `client.go` only, where the one client refuses to follow a redirect,
    refuses any URL that is not https unless its host is loopback, and caps
    every body at one mebibyte (go-oidc reads discovery, the JWKS and the
    token response with `io.ReadAll`). It is built only when an issuer is
    configured and contacts the provider only once somebody starts a sign-in,
    so a provider that is down costs that sign-in and not the console.
    *(gate: `TestAGoodSignInEstablishesWhoAndWhichRole`,
    `TestTheIDTokenIsCheckedClaimByClaim` (wrong audience, expired, bad
    signature, wrong issuer, missing or wrong nonce, missing iat, iat beyond
    the skew either way, missing subject, two audiences without `azp`, `azp`
    naming another client, and both boundaries that must complete),
    `TestAStateIsSpentByItsFirstUse`, `TestAStateFromAnotherBrowserIsRefusedAndBurned`,
    `TestAStateOlderThanItsLifetimeIsRefused`, `TestThePendingRowHoldsNoState`,
    `TestAnErrorOrNoCodeFromTheProviderIsRefused`,
    `TestTheClaimsThatNameAndMapAreReadStrictly` (a missing, numeric, empty,
    129-byte, control or bidi-override name; a groups claim that is missing,
    a number, an object, unmapped or empty, a single string, a mixed array),
    `TestTheProviderIsNotContactedUntilASignInStarts`,
    `TestAProviderThatIsDownIsUnreachableNotACrash`,
    `TestADiscoveryDocumentNamingAnotherIssuerIsRefused`,
    `TestADiscoveredAuthorizationEndpointOverPlainHTTPIsRefused`,
    `TestWhatTheProviderSaysReachesTheJournalBoundedAndPlain`,
    `TestAResponseOverTheCapIsRefusedNotRead`, `TestNoRedirectFromTheProviderIsFollowed`,
    `TestLoadIsOffWhenNothingIsConfigured`, `TestLoadRefusesWhatIsHalfConfiguredOrUnsafe`,
    `TestTheRoleMappingIsStrictAndHasNoDefault`,
    `TestTheClientSecretComesFromOnePlaceAndNeverPrints` in `internal/sso`;
    `TestTheSignInClientReachesOnlyHTTPSOrLoopback`, `TestTheSignInClientIsTheGuardedOne`
    in its internal test; `TestTheFirstExternalSignInCreatesTheAccountAtTheMappedRole`,
    `TestARoleChangeAtTheProviderAppliesAtTheNextSignIn`,
    `TestNoMappedRoleRefusesAndEndsEverySession`, `TestNoMappedRoleNeverCreatesAnAccount`,
    `TestALocalAccountIsNeverAdoptedByName`, `TestTheSubjectNotTheNameIsTheLink`,
    `TestAnExternalAccountHasNoUsablePassword`,
    `TestAnAccountAnAdminRemovedComesBackAtTheMappedRole`,
    `TestExternalSignInRefusesWhatIsNotAnIdentity`, `TestExternalSignInIsJournaled`
    in `internal/auth`; `TestSignInThroughTheProviderCreatesTheAccountAndASession`,
    `TestEveryRefusedSignInLeavesNoSessionAndNoAccount`, `TestAReplayedCallbackIsRefused`,
    `TestACallbackInABrowserThatDidNotStartItIsRefused`,
    `TestARoleDowngradeAtTheProviderAppliesAtTheNextSignIn`,
    `TestRemovalFromTheGroupEndsEverySessionAtTheNextSignIn`,
    `TestTheSignInPageReachesTheProviderByALinkNotAForm`,
    `TestWithNoProviderTheOIDCRoutesAreNotThere`,
    `TestTheClientSecretAppearsInNoPageAndNoJournalLine` and, for the second
    door, `TestOnlyTheDeliveryPackageAmongThoseTheConsoleImportsReachesTheNetwork`
    in `internal/web`, every one against `internal/sso/ssotest`, an identity
    provider in the test process with its own RSA key and a second key its
    JWKS never names. Twenty-one `fail` cases and two `pass` cases in
    `gates-have-teeth.sh`, each switching one check off where it is made, plus
    the existing egress case's expectation widened to the two doors. One of
    them was TOOTHLESS on its first run, measured 2026-10-07: with the state
    read rather than spent, `TestAReplayedCallbackIsRefused` still passed,
    because the fake provider refuses a code exchanged twice, so the replay
    failed for the provider's reason; the case is held by
    `TestAStateIsSpentByItsFirstUse`, which also requires the replay never to
    reach the token endpoint.)*
    What this does not do: a person removed from the group who never signs in
    again keeps a session already open until it expires (twelve hours), because
    nothing here is told of the removal (no back-channel logout, no SCIM); an
    admin's role change on `/accounts` for a provider's account lasts until
    that person's next sign-in, which sets it back to the mapping; an account
    that existed before the provider was configured cannot be linked to an
    identity at all (the name is refused), so moving existing people onto the
    provider means removing their local account first; the provider's
    `userinfo` endpoint is not read, so a groups claim the provider puts only
    there is not seen; and no real provider (Entra ID, Okta, Keycloak, Google)
    has been run against this, only the one in the test process.

75. **With a provider configured, nobody registers through the form, and
    `-oidc-only` leaves a password only to the command line's break-glass
    account.** Invariant 10 opens `/signup` to the first comer while no admin
    exists. With a provider, that is exactly the moment the provider demotes
    the last admin, so the form is closed outright while an issuer is
    configured (`Server.signupOpen`), and an installation with no account yet
    shows the sign-in page, not the registration form. `-oidc-only`
    (`COSTCREW_OIDC_ONLY`) switches password sign-in off for every account
    except one whose password was set with `-set-password`, recorded in
    `break_glass` by `auth.SetPassword`, the one way back in when the provider
    itself is down. Any other account's right password answers exactly what a
    wrong one does, after the same hashing work (`auth.AuthenticateBreakGlass`,
    invariant 62 kept), so the form cannot be asked which accounts are the
    break-glass ones. Without `-oidc-only`, local password sign-in is unchanged.
    *(gate: `TestRegistrationIsClosedWhileAProviderIsConfigured`,
    `TestOIDCOnlyRefusesPasswordsExceptTheCommandLinesBreakGlass` and
    `TestAProviderThatIsDownLeavesPasswordSignInWorking` in `internal/web`;
    `TestUnderOIDCOnlyAPasswordSignsInOnlyToABreakGlassAccount` in
    `internal/auth`. Two `fail` cases in `gates-have-teeth.sh`.)*
    What this does not do: an installation switched to `-oidc-only` whose
    admin signed up through the form has no break-glass account until
    somebody runs `-set-password` for one; and a break-glass password is as
    strong as whoever chose it, with no second factor.
76. **A typed hint from typryx is a suggestion that decides nothing, and only
    the fields its template names leave.** `@decided 2026-10-07`: before an
    analyst works an anomaly, the console asks typryx (TAIPANBOX/typryx) for
    its `triage.anomaly_class` answer, the class and its probability, keeps it
    with the backend that produced it, shows it on the anomaly page as a
    suggestion labelled with its source, and puts it into the analyst's packet
    as a hint the analyst may disagree with. It is asked by the console after
    detection (`-typryx-url`, or `COSTCREW_TYPRYX_URL`; the key from
    `COSTCREW_TYPRYX_KEY` only, never a flag) and by the runner on `-live`
    before a task's packet is built (a dry run asks nothing, because a hint
    from a hosted backend is metered there).

    What leaves is decided by the template, not by this console: the client
    reads the template's `fields` from typryx's own `GET /v1/templates` and
    sends exactly those, picked from a closed vocabulary (`typryx.Offered`:
    the anomaly line, the registered changes, desk, service, day, direction,
    excess) that holds no team, owner, agent, analyst or person. A template
    naming a field outside it gets no hint and nothing is sent. typryx holds
    back anything else on its own side too; this side does not rely on that.

    The answer is checked again here rather than trusted: one of the
    template's own options, a probability distribution over exactly those
    options, each in 0 to 1, summing to one within 0.01, the answer carrying
    the highest, an answer id typryx mints, a known backend. typryx's backend
    names map onto the three data modes the launchers use: `jev` (Jev, hosted
    by TypeSafe AI), `own-model` (its `openai-logprobs` backend pointed at a
    model the operator runs) and `off` (its `stub` backend, not a model's
    judgement); any other name is not kept. Every failure (unreachable, a
    timeout, a non-200, an answer that does not validate, a body over 64 KiB, a
    redirect, which is never followed) is "no hint" with a reason that never
    echoes what typryx sent, stored and shown as such. A failure never
    overwrites an answer, and an answered anomaly is never asked again.

    typryx may hand what it is sent to a hosted model, so the installation's
    `-prompt-data` setting (invariant 70) governs it as it governs a packet:
    under `masked` every name the store holds is replaced by its token and a
    driver's label is withheld; under `aggregates` the service is not offered
    (a template naming it gets no hint), the anomaly line carries none, and no
    registered change is sent. In the packet, `masked` drops the model's name
    (a name the store's list does not hold) and masks the rest with the
    packet, and `aggregates` sends no hint section, because a hint is a cause.
    The six `hint_*` text columns are classified in `promptfixture.Classes`,
    and the fixture plants an answered and a failed hint so invariant 70's
    gate reads the section in every mode.

    The hint lives in eight nullable `hint_*` columns on `anomalies`
    (`anomaly.EnsureHintColumns`, run only when typryx is configured);
    `anomaly.SaveHint` names those columns and no other, so a hint cannot move
    an anomaly's state, owner or reason, and nothing in this repository reads a
    hint to decide anything. Detection is never held: the console's pass runs
    beside the listener after detection, and stops after three asks in a row
    that typryx never answered, leaving the rest for the next start. Each
    outcome goes on the journal and the bus as `anomaly_hinted` (`info`): the
    anomaly id, which backend answered, the model, the class and its
    probability, the answer id, the NAMES of the fields sent and how many typryx
    held back, or the reason there is no hint; never a field's value. The
    bench's driver-hiding packet carries no hint, because the hint was asked
    with the change registry in its state.

    What this does not do: it does not check what typryx does with the fields
    once they arrive, or which backend is really behind it (the backend name is
    typryx's own claim); it does not measure whether a hint is right (typryx's
    own calibration and typryx-evalset do that); `-due` asks nothing, because
    cadence-due work is not anomaly work; and `anomaly_hinted` is not yet in
    agent-passport's registry (SPEC 6.2), a follow-up.
    *(gate: `TestOnlyTheTemplatesFieldsLeave`,
    `TestTheTemplateDecidesWhichFieldsLeave`,
    `TestATemplateNamingAFieldThisConsoleDoesNotSendGetsNoHint`,
    `TestEachBackendIsRecordedWithItsDataMode`,
    `TestHostileAnswersAreNoHintNeverAGuess` (22 hostile shapes),
    `TestAHostileModelNameIsDroppedNotShown`, `TestARedirectIsNotFollowed`,
    `TestATimeoutIsNoHintWithAReason`, `TestUnreachableIsNoHintWithAReason`,
    `TestATypryxWithoutTheTemplateIsNoHint`, `TestATemplateThatIsNotAChoiceIsNoHint`,
    `TestRecentChangesAreCappedAtTenAndScopedToTheDeskAndService`,
    `TestTheURLAndTheKeyComeFromTheirEnvironmentTwins`,
    `TestTheKeyTravelsInItsHeaderAndNowhereElse`, `TestNormalizeURL`,
    `TestANilClientAsksNothing`, `TestAHintDecidesNothing` (every table but
    the hint columns compared row for row),
    `TestTheBusRecordsTheBackendNeverTheFields` (through a real
    `stack.Emitter`), `TestANoHintIsReportedWithItsReason`,
    `TestAPassStopsAfterThreeAsksTypryxNeverAnswered`,
    `TestATypryxThatHangsCostsBoundedTime`,
    `TestWhatTypryxIsSentFollowsThePromptDataSetting` (over invariant 70's
    fixture and checker, all three modes),
    `TestAnAnswerIsKeptAndNeverAskedAgain`, `TestACancelledPassStopsAtOnce`
    in `internal/typryx`; `TestSaveHintNeverMovesTheAnomaly`,
    `TestEnsureHintColumnsIsSafeToRunTwice`,
    `TestAStoreWithoutTheHintColumnsHasNoHintAndRefusesAWrite`,
    `TestHintSourceNamesEachDataMode` in `internal/anomaly`;
    `TestTheTriagePacketCarriesTheHintAsASuggestion`,
    `TestANoHintReasonReachesThePacket`,
    `TestTheBenchHidingPacketCarriesNoHint` in `internal/deliver`;
    `TestTheAnomalyPageShowsTheHintLabelledWithItsSource`,
    `TestTheAnomalyPageSaysWhyThereIsNoHintAndEscapesIt` in `internal/web`;
    `TestADryRunAsksTypryxNothing`, `TestALiveRunAsksTypryxBeforeTheTaskIsPriced`,
    `TestALiveRunWithNoCeilingAsksTypryxNothing`,
    `TestABadTypryxURLIsRefusedBeforeTheStoreOpens`,
    `TestTheRunnersPacketCarriesTheHintAndAnAnswerIsNotAskedAgain` in
    `tools/run`; `TestAStartWithTypryxStoresHintsAndReportsTheBackend` in
    `internal/manifest`, against the built binary; invariant 70's
    `TestNoRealIdentifierLeavesInMaskedOrAggregatesPackets` and
    `TestMaskedPacketsKeepEverySectionHeaderTheirModeSends` over the hint
    section. Twelve `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*

77. **With typryx unset nothing changes, and typryx is the console's third
    door, opened at start and never by a page.** The console without
    `-typryx-url` adds no column, asks nothing, and renders the packets and
    the anomaly page it rendered before typryx existed, byte for byte. The
    packet half is held by a golden file written by its own test against
    `main` before the hint was added (`internal/deliver/testdata/triage_packets.golden`,
    the first eight anomaly tasks of the seeded board), so re-writing it is a
    visible decision in the diff, not a quiet re-baseline. Configured,
    `internal/typryx` is the third package, beside `internal/deliver` and
    `internal/sso`, that the console reaches and that builds an outbound
    request (invariant 64's `doors`, held to `typryx.go`), it is reached from
    `cmd/costcrew` only,
    never from anything `internal/web` imports, and `typryx.HintAnomalies`
    is called from one place there. A typryx that never answers does not
    hold the start: the built console listens while the ask is still waiting.

    What this does not do: the page half compares the page before and after
    the migration on the same server rather than against a file, because the
    page carries the day it was rendered ("open for N days"); the whole HTTP
    surface was compared against `main` once, by hand, with the parity tool
    (PR body), not by a gate; and it reads today's source, the same limit
    invariant 64 states, so a client built some other way would not be seen.
    *(gate: `TestWithTypryxUnsetTheTriagePacketIsByteIdentical`,
    `TestTheMigrationAloneChangesNoPacket` in `internal/deliver`;
    `TestWithoutAHintTheAnomalyPageIsByteIdentical`,
    `TestTypryxIsAskedFromTheConsolesStartNeverFromAPage` and the widened
    `TestOnlyTheDeliveryPackageAmongThoseTheConsoleImportsReachesTheNetwork`
    in `internal/web`; `TestWithoutTypryxTheConsoleAddsNoHintColumn` and
    `TestATypryxThatHangsNeverHoldsTheConsolesStart` in `internal/manifest`,
    against the built binary. Three `fail` cases and one `pass` case in
    `gates-have-teeth.sh`.)*

78. **What a download carries is data: never markup in a Markdown file,
    never a formula in a CSV, and never a second parameter in its file
    name.** The downloads are opened where this console cannot help: the
    executive packet and the results in a Markdown viewer that renders HTML,
    every `/export/*.csv` in a spreadsheet that evaluates formulas. Several
    of their values arrive from a file somebody else produced (a FOCUS
    export's `ServiceName`, `x_unit`, `x_agent_id`), and they were written in
    raw: a pipe in a service name made a column of its own, a newline ended
    the row and could open a heading, a `<script>` ran in the viewer, a
    `[x](javascript:...)` became a link, and a cell starting with `=`, `+`,
    `-` or `@` ran in the spreadsheet. Every file name was concatenated into
    `Content-Disposition`, so a quote and a semicolon in a period read from
    the store, or in the `source` the budget export takes from its URL, added
    parameters of their own (a `filename*` renames the download).

    `internal/web/download.go` holds the three rules and every download goes
    through them. `mdText` writes `<`, `>` and `&` as entities,
    backslash-escapes the Markdown punctuation that makes a link, an image,
    emphasis, code or a column break, turns CR, LF, tab and the Unicode line
    and paragraph separators into a space, drops other control and format
    characters, and keeps everything else, letters in any script included.
    `writeCSV` takes a kind per column (`textCol`, `numberCol`) and `csvCell`
    neutralises a cell that starts with `=`, `+`, `-`, `@`, a tab or a CR by
    a leading apostrophe (OWASP's guidance for CSV injection), keeping the
    value otherwise whole. The kind decides one thing: in a number column a
    plain number (`-?digits(.digits)?`, the shape `money.Cents.String` and a
    fixed-precision `FormatFloat` write) is left alone, so a negative
    variance stays a number a SUM adds; in a text column there is no such
    exception, because a spreadsheet evaluates `-2+3` as readily as `=2+3`.
    `setDisposition` builds the header with `mime.FormatMediaType`, which
    quotes a file name that needs it. `x_unit` itself is now held at the
    reader (`plainUnitName`, `internal/connectors/tokenfusefocus.go`) to the
    rule a unit name is held to elsewhere: at most `xUnitMaxBytes` (128),
    valid text, no control, format or separator character, not starting with
    `=`, `+`, `-` or `@`; a row that breaks it is refused with a reason naming
    `x_unit`, never carried. The same reader now counts refused rows whole
    (`RefusedRows`) and names only the first `focusRefusalsShown` (20), where a
    file of a million bad rows used to build a sentence of a million clauses,
    and it no longer follows a symbolic link or opens anything but a regular
    file in its folder: `focusFolder` reads each entry's own type from
    `os.ReadDir`, names what it passed over in the sentence, and
    `processFocusFile` asks again with `os.Lstat` just before reading.
    *(gate: `TestTheExecPacketKeepsAnImportedValueAsText`,
    `TestADownloadsFileNameIsOneParameterWhateverItCarries`,
    `TestACSVExportNeutralisesAFormulaAndKeepsANegativeNumber` (through the
    console's own routes, the values planted in the store the way a reader
    leaves them), `TestCSVCellNeutralisesByColumnKind`,
    `TestMDTextKeepsAValueReadableAndInert`,
    `TestEveryDownloadIsNamedThroughOneHelper` (the literal header name may
    appear in one non-test file of `internal/web`, once) in `internal/web`;
    `TestXUnitIsRefusedUnlessItIsAPlainBoundedName`,
    `TestRefusalsAreCountedWholeButNamedOnlyForTheFirstFew`,
    `TestALinkInTheFolderIsNotFollowedAndIsNamed` in `internal/connectors`.
    Eight `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*
    What this does not cover: the HTML results export
    (`/export/results.html`) is escaped by its own template, not by these
    rules; `budgetrecommendations.go` and `rightsizing.go` shared `focusFiles`
    and so did not follow a link, but they named every refused row and said
    nothing about a link they passed over, and `saasseats.go` had its own
    walk and did follow one (both closed by invariant 86); the
    `os.Lstat` before reading narrows the window in which a regular file can
    be swapped for a link, it does not close it; and `mdText` makes a value
    inert in a Markdown viewer, not in every renderer somebody might paste
    the text into.

79. **No cache keeps a page or a download of this console.** Every page and
    download is the estate's money, a person's decisions or a CSRF token,
    and none said anything about caching, so a browser on a shared machine
    wrote them to disk, the back button showed them after sign-out, and a
    proxy in front was free to store them. `noStore`
    (`internal/web/edge.go`, beside invariant 59's security headers) sets
    `Cache-Control: no-store` in `ServeHTTP` before routing, so no handler
    can leave it out, the redirect a stranger is turned away with and the
    404 included. `no-store` and not
    `private` or `no-cache`, because those still let a copy be written down.
    `/static/` is the one exception: the stylesheet holds nothing about the
    estate and every page shares it.
    *(gate: `TestEveryGuardedResponseIsMarkedNoStore`, which walks every GET
    route registered in `server.go` as a signed-in person and three as a
    stranger, and `TestTheStylesheetIsNotMarkedNoStore`, in `internal/web`.
    Two `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*
    What this does not do: it does not clear what a browser cached before
    this change, and it says nothing to a cache that ignores the header.

80. **A provider's own usage and cost are read from a folder, strictly,
    exactly and once, and the console never calls the provider for them.**
    The crew's agents share one provider API key, so which agent spent what
    is known only from the gateway's per-call rows (`ai_calls`, invariant
    25); the provider sees one key. The control that keeps that attribution
    honest is the reconciliation in invariant 81, and this is its provider
    half. `anthropic-usage` and `openai-usage`
    (`internal/connectors/providerusage.go`) read a folder of the providers'
    own JSON reports into `provider_usage` (one row per connector, report,
    day, model, token type, API key and workspace or project: tokens for a
    usage report, exact micro-dollars for a cost report) and
    `provider_usage_days` (which days each report covered). The endpoints and
    fields relied on are pinned in that file's header with the URL and the
    read date (2026-10-07): Anthropic's `usage_report/messages` and
    `cost_report`, whose amount is a decimal STRING in cents; OpenAI's
    `usage/completions` and `costs`, whose amount is a JSON NUMBER in
    dollars, read from the public OpenAPI document at a pinned commit because
    the reference pages answered 403. Neither provider's documentation names
    a charge for these reports, so both entries are `Metered: false`; that is
    a reading of their documents, not a measured bill.

    The console reads only the folder because invariant 64 holds that it
    makes no outbound call of its own (`internal/web/egress_test.go` walks
    every package the console imports, and `internal/connectors` is one).
    The network half is a separate binary, `costcrew-usage` (`tools/usage`),
    in the image and declared in `components.json`, which no package the
    console imports imports. It sends only GET requests to the four report
    endpoints, never calls a model, reads the admin key from
    `ANTHROPIC_ADMIN_KEY` or `OPENAI_ADMIN_KEY` and from nowhere else, never
    writes it to the folder, redacts it from anything printed (a provider
    error body can echo it), and refuses every redirect, because Go's client
    copies a custom header such as `x-api-key` to wherever a redirect points.
    It stops on a repeated page cursor and after 400 pages, refuses a
    response over 32 MB, and checks what it fetched with the SAME parser the
    console reads with (`connectors.ParseProviderUsageFile`) before writing a
    byte, atomically and 0600. The catalogue entries ask the console for no
    secret: the earlier `anthropic-usage` entry named `ANTHROPIC_ADMIN_KEY`
    as a console input, which a reader of a folder never needs.

    Strict means: JSON keys are matched EXACTLY and a duplicate key refuses
    the file (`encoding/json` alone matches keys case-insensitively and lets
    the last duplicate win, so a second `amount` or an `AMOUNT` would
    otherwise replace the real figure); a field of the wrong type, a token
    count that is not a plain non-negative integer or is over ten
    quadrillion, an amount over ten million dollars in one row, an exponent
    past 40 (checked before `big.Rat` sees it: `1e999999999` would not come
    back), a byte that is not UTF-8 (`encoding/json` quietly turns one into
    U+FFFD, so a model name with a broken byte would be stored as something
    nobody wrote; found by this change's own shape test, which went red with
    the file accepted), a bucket that is not one whole UTC day, the same day twice in one
    file (a pagination loop saved to disk), a currency other than USD, a
    control character in an id or a model, and a last page that says more
    pages exist each refuse the whole file, by name, and nothing it carries
    reaches the store while a good file beside it still lands. Unknown fields
    are ignored, because both providers add fields and refusing them would
    refuse every export the month one is added. Exact means: an amount is
    read with `math/big`, never `float64`, scaled to micro-dollars and
    rounded half away from zero once per provider row, which is already a
    day's aggregate. Once means: a day's rows are REPLACED, never added to,
    so a second import changes nothing, and when two files carry a day the
    one whose name sorts last wins (`costcrew-usage` names files by the time
    it fetched them). It never writes `charges`: the provider's figure is a
    check on the gateway's, not a second copy of the same money.

    What it does not do: no live read of either provider has been made from
    this repository (the bounded live check was not run: looking for an
    admin key in the Keychain was refused by the session's permission
    classifier, so no key was found to try); OpenAI's line item is read as
    "model, token type" from the specification's own example, not from a
    documented grammar, and one in another shape is kept whole as its own
    model; Anthropic's cost report carries no API key (only a workspace) and
    no Priority Tier cost at all, both stated on the connector and the page.
    *(gate: `TestAnthropicUsageFolderIsRead`, `TestOpenAIUsageFolderIsRead`,
    `TestBothUsageConnectorsAreBuiltAndFree`,
    `TestProviderUsageTestDescribesAndWritesNothing`,
    `TestProviderUsageImportTwiceChangesNothing`,
    `TestALaterFileReplacesADayRatherThanAddingToIt`,
    `TestProviderUsageHostileInput` (22 hostile files, each beside a good
    one), `TestOpenAIHostileInput`, `TestAnUnknownFieldNeverChangesAKnownOne`,
    `TestDecimalMicrosIsExactAndBounded` (including `0.0000035`, which a
    float64 route rounds to 3 micro-dollars instead of 4),
    `TestMicrosExact`, `TestProviderUsageFolderBoundaries`,
    `TestProviderUsageNeverWritesCharges`,
    `TestEveryFieldShapeIsRefusedWithItsOwnReason` (49 shapes, each refused
    with a reason that names the field), `TestParseProviderUsageFileCountsWhatItRead`,
    `TestTooManyPagesOrValuesAreRefused`, `TestASumThatWouldWrapIsRefused`,
    `TestTheRefusalListIsBounded` in `internal/connectors`;
    `TestAnthropicFetchWritesWhatTheConsoleReads`,
    `TestOpenAIFetchSendsABearerAndRepeatedGroupBy`,
    `TestAPaginationLoopIsStoppedAndNothingIsWritten`,
    `TestAPageCapStopsAProviderThatNeverEnds`,
    `TestARefusedKeyIsReportedForScopeAndNeverEchoed`,
    `TestARedirectIsNotFollowedSoTheKeyGoesNowhereElse`,
    `TestAResponseTheConsoleWouldRefuseIsNotWritten`,
    `TestAnOversizedResponseIsRefused`, `TestDryRunFetchesChecksAndWritesNothing`,
    `TestTheFlagsAreCheckedBeforeAnyRequest` in `tools/usage`, all against
    `httptest` fakes. Held from outside this change:
    `TestOnlyTheDeliveryPackageAmongThoseTheConsoleImportsReachesTheNetwork`
    (invariant 64); `TestEveryTextColumnIsClassified` (the prompt-data
    gate), whose fixture imports both provider-usage folders, so a text
    column added to `provider_usage` or `provider_usage_days` without a
    class in `internal/promptfixture.Classes` goes red (checked by removing
    `provider_usage.model`'s class: "text columns with no decision on whether
    they are identifiers: provider_usage.model"); and
    `TestEveryBinaryThisRepositoryBuildsIsDeclaredAndTheReverse`
    with `TestTheDockerfileShipsExactlyTheBinariesTheManifestSaysItDoes`
    (invariant 60). `TestASecretIsNeverRendered` was retargeted from
    `anthropic-usage`, which no longer names a secret, to `openrouter-usage`,
    the one entry that still does, with the property unchanged. Nine
    `fail` cases and one `pass` case in `gates-have-teeth.sh`.)*

81. **The reconciliation sets the provider's amount beside the gateway's sum
    for each day and model, and the gap is never absorbed.**
    `connectors.Reconcile` (`internal/connectors/reconcile.go`), the page
    `/reconciliation` and the CSV `/export/reconciliation.csv`
    (`internal/web/reconciliation.go`): for each day and model, the
    provider's cost (`provider_usage`, invariant 80), the sum of the
    gateway's UNBLOCKED rows for the same provider (`ai_calls.provider`,
    which TokenFuse writes as `Anthropic` or `OpenAI`, compared without
    case), the gap (gateway minus provider) and one status: `provider
    missing` when the provider's cost report was not read for that day at
    all, which is a different fact from the provider billing nothing (a
    covered day with no row for the model, which reads as `gateway over`
    when the gateway has spend there); otherwise `matched` when the gap is
    within the larger of `tolerance_cents` (default 1) and `tolerance_bp` of
    the provider's figure (default 50, half a percent), and `gateway under`
    or `gateway over` beyond it. Integer arithmetic throughout, with the
    totals checked for overflow. The gap is never absorbed: a matched row
    still prints its gap, a model only one side knows is a row of its own
    (Anthropic's web search cost, which has no model, is one), the window's
    whole gap is a tile on the page and the last line of the CSV, and every
    amount carries all six decimals, because a reconciliation rounded to
    cents hides the drift it exists to show. Tokens sit beside the money
    and do not decide the status: whether the gateway's `tokens_in` counts
    cache reads is the gateway's definition, not the provider's.

    The gateway's rows carry no API key, so "the same key" is a scope the
    operator states on the connector (`api_key_ids`, and `workspace_ids` or
    `project_ids`), and the page prints the scope it applied in a sentence.
    Anthropic's cost report has no key, so there the key filter narrows the
    tokens and never the money, and the sentence says so. Reading the page
    creates no table and writes nothing; it has no form; a viewer reads it;
    the CSV goes through the console's one `writeCSV` (invariant 78), with
    the model, which a provider's JSON supplies, as a text column, so a name
    starting `=` reaches a spreadsheet as text, and the six-decimal amounts,
    negative gaps included, as number columns a SUM still reads.

    What it does not do: model names are compared exactly, so a gateway
    that records an alias (`claude-sonnet-4-5`) where the provider reports
    a dated id shows as two rows, one `gateway over` and one `gateway
    under`, rather than being matched by a guess; and a day is a UTC day on
    both sides, which is what both providers' daily buckets and the
    gateway's `ChargePeriodStart` give.
    *(gate: `TestReconcileSetsTheProviderBesideTheGatewaySum`,
    `TestTheGapIsNeverAbsorbed`, `TestReconcileToleranceBoundary` (the
    edge, one micro-dollar past it, and a zero tolerance),
    `TestAProviderZeroIsNotProviderMissing`,
    `TestReconcileReadsOnlyThisProvidersUnblockedCalls`,
    `TestReconcileScopesByKeyAndWorkspace`,
    `TestReconcileOnAFreshStoreIsEmptyAndCreatesNothing`,
    `TestReconcileDefaultWindowEndsOnTheLatestDay`,
    `TestReconcileRefusesABadWindow`, `TestReconcileConnectorsAreTheTwoProviderReaders`,
    `TestReconcileWithOnlyTheGatewaysRows` in `internal/connectors`;
    `TestTheReconciliationPageShowsTheGapAndTheStatus`,
    `TestTheReconciliationCSVCarriesEveryRowAndTheGapLine`,
    `TestTheReconciliationPageSaysWhenThereIsNothingToReconcile`,
    `TestTheReconciliationRefusesAnUnknownConnectorOrABadWindow`,
    `TestAViewerReadsTheReconciliation`,
    `TestTheAIPageAndTheConnectorLinkToTheReconciliation` in
    `internal/web`; `/reconciliation` is on `TestPagesRenderTheSameTwice`'s
    path list, and invariant 1's walk covers both new GET routes. Five
    `fail` cases and one `pass` case in `gates-have-teeth.sh`; the CSV's
    formula guard is invariant 78's own, and its cases hold it.)*

82. **What a thinking model generated is counted as output, whichever way its
    server splits the count.** @measured control call to Vertex AI's
    OpenAI-compatible endpoint (google/gemini-2.5-flash) through the local
    engine, 2026-10-07, recorded in the R3 run folder of that evening: a
    non-streamed answer's usage was `completion_tokens` 59,
    `completion_tokens_details.reasoning_tokens` 560, `prompt_tokens` 14,
    `total_tokens` 633. Google's `completion_tokens` leaves the reasoning out
    (633 = 14 + 59 + 560); OpenAI's keeps it inside (total = prompt +
    completion). The three readers of the OpenAI-shaped usage block (the
    single-shot openrouter and local calls in `internal/deliver`, the tool
    loop's round in `tools/run`) read `completion_tokens` alone, so a thinking
    model's round was counted at 59 output tokens of 619: the token ceiling of
    invariant 73, the runner's own price when no settlement header arrives
    (invariant 51), and the `tool_call` event's `output_tokens` all saw a
    tenth of it. Now all three decode into one type, `deliver.OpenAIUsage`,
    and read `OutputTokens()`: `completion_tokens`, or `total_tokens` minus
    `prompt_tokens` when that is larger. For OpenAI's shape the two are equal,
    so nothing is counted twice; `reasoning_tokens` is deliberately not read,
    because it is inside the completion on one vendor and outside on the
    other. A total that is absent, below zero, smaller than its own parts or
    smaller than the prompt never lowers the count and never underflows it,
    and a negative prompt is not believed as a reason to raise it.

    The reservation side, which is reasoning and not a measurement: a round's
    output is bounded in every worst case by the `max_tokens` the request
    sends (`openRouterBody`), and whether Vertex's OpenAI-compatible endpoint
    holds reasoning inside that bound is NOT measured here (the control
    call's own `max_tokens` was not recorded, and no call was made for this
    change). If it does not, a round can generate more than its reservation
    allowed for. Nothing new then goes wrong silently: the count is now the
    real one, it is booked above the reservation, and the next task is
    checked against it, the same after-the-fact limit invariants 44 and 73
    already state for a conversation that grows from round to round.

    What this does not do: it does not fix the gateway's own count
    (TokenFuse reads `completion_tokens` alone too, a separate fix in that
    repository), so on a gateway route the settled CHARGE stays whatever the
    gateway settled while the token counts here are right; it does not touch
    the Anthropic wire, whose `output_tokens` already includes thinking, or
    Bedrock; and it does not price reasoning differently from other output,
    which is how the measured vendor bills it.
    *(gate: `TestALocalCallCountsAThinkingModelsReasoningAsOutput`,
    `TestAnOpenRouterCallCountsAThinkingModelsReasoningAsOutput` (seven usage
    shapes each, through `deliver.Call` against a fake server, the openrouter
    one through the OpenAI-shaped gateway so nothing leaves loopback),
    `TestOpenAIUsageOutputTokens` (the rule on its own, the extremes of `int`
    included) in `internal/deliver`;
    `TestTheToolLoopsRoundCountsAThinkingModelsReasoningAsOutput` (the round
    parser on both OpenAI-shaped engines) and
    `TestTheTokenCeilingCountsAThinkingModelsReasoning` (a whole local task:
    the ceiling counts 633, the price is 14 in and 619 out, the event says
    619, and the next task is refused for the room the reasoning used) in
    `tools/run`. @measured `go test ./internal/deliver ./tools/run -run
    ThinkingModel -count=1` 2026-10-07 at `e6e6118`, before the fix: "counted
    14 in and 59 out, want 14 and 619" on both calls and both rounds; "the
    token ceiling counted 73 tokens, want 633"; "tasks.live_micros = 132000,
    want 1252000"; "the tool_call event says output_tokens = 59, want 619";
    and the second task let through. Three `fail` cases and one `pass` case
    in `gates-have-teeth.sh`: the round reading `completion_tokens` alone, the
    shared rule ignoring the total, a total smaller than its parts believed,
    and the rule rewritten as one `max`, which must not trip it.)*

83. **No tracked file quotes the owner or attributes a decision to him by
    name.** This repository is public. `@decided 2026-09-09`: in any public
    repository there is no verbatim quote of the owner, no provenance marker
    carrying his name, and no sentence saying that he said, asked, decided
    or wanted something; a decision is still recorded, as `@decided` with
    its date and a paraphrase, and that line is never edited afterwards;
    his name as author, maintainer or copyright holder is not covered.
    `@decided 2026-10-08`: this repository is cleaned of it completely.
    Measured that day, before the change: 72 markers in 54 files (scenario
    headers in 28 feature files, Go comments, `roles.yaml`, the stylesheet,
    and five parity captures whose driver source was the marker), and 148
    lines of Ukrainian prose in his words. Every one became `@decided` with
    the same date and an English paraphrase; where the quote was the whole
    of a scenario header, the paraphrase is the header now. The five parity
    captures were rewritten through `parity mutate`, marker to `@owner`, so
    each body's sha256 and the capture's digest still describe it.

    `TestNoTrackedFileQuotesOrAttributesTheOwner` reads every file git
    tracks, binary files aside, and refuses four shapes on the line they
    occur on: the old marker (an at-sign and his first name, any case); a
    guillemet on a line that also carries Cyrillic; Cyrillic in prose, which
    is anywhere in a non-Go text file and inside a comment of a Go file (read
    with `go/scanner`, so a comment is a comment); and his first name
    capitalised as a word outside a line about authorship (copyright, the
    copyright sign, author, maintainer). URLs are blanked first, with the
    same `urlSpan` the document gate (invariant 48) uses, so a name inside an
    address passes. A Go string literal may carry Cyrillic, because
    hostile-input tests need non-Latin text, and so may a file under a
    `testdata/` directory. The test refuses to report a clean tree when it
    read fewer than 100 text files, no feature file or no Go file. The rule
    and its own tests assemble every string that would trip it (the name
    from two pieces, the guillemets as `\u00ab` escapes), because they are
    tracked files it reads; the harness cases do the same with bash
    concatenation and `\x` escapes.

    What this does not catch: an English quote of his words in ordinary
    quotation marks, an attribution that does not use his name ("the owner
    said"), and a paraphrase that is in fact a translation. Those are prose
    a reader judges. It reads only what git tracks. Git history still holds
    every old line; rewriting history is a separate decision and was not
    taken here.
    *(gate: `TestNoTrackedFileQuotesOrAttributesTheOwner`,
    `TestTheOwnerQuoteWalkSeesEveryShapeItNames` (sixteen shapes, so the
    clean tree is the rule finding nothing and not the rule unable to find
    anything) and `TestTheOwnerQuoteWalkLeavesTheseAlone` (twelve) in
    `internal/manifest`. @measured `go test ./internal/manifest -run
    TestNoTrackedFileQuotesOrAttributesTheOwner -count=1` 2026-10-08 against
    `origin/main` at `eeee11e` with only the test file added: 240 findings,
    72 of them the marker, 6 guillemet quotations, 148 lines of Ukrainian
    prose and 14 attributions by name. Four `fail` cases and one `pass` case
    in `gates-have-teeth.sh`: the marker back on a scenario header, a
    Ukrainian sentence back in a Go comment, guillemets around Cyrillic
    inside a Go string, the name back as the one who found a defect, and a
    copyright line with the name and the marker's shape inside URLs, which
    must not trip it.)*
84. **A run on the local engine sends the operator's server no more tasks at
    once than the operator said it answers, one by default, and a later
    round's prompt is never counted below the round before it.** @measured
    2026-10-08 on an 8-vCPU VM with Ollama on CPU answering one request at a
    time (the R2 run of that evening): `costcrew-run -sprint 20 -engine local`
    kept four tasks in flight, the vendor width, and each round to the local
    engine has a five-minute client timeout (`deliver.LocalRoundTimeout`); 17
    of 19 tasks were blocked with "no answer in time" while they waited in the
    server's own queue, and the same 19 run one at a time all finished (mean
    163 s each). Now `spend()` keeps two queues, each in the run's own order
    and each with its own workers: the vendor engines four at once
    (`vendorParallel`, unchanged), the local engine `-local-parallel` at once,
    1 when it is not set (`localParallel`), refused below 0 or above 64 before
    the store opens (`localOptions.apply`, `localParallelMax`; 0 reads as 1).
    A vendor task never waits for a local slot. The run says how many local
    tasks it runs at a time on the line after `LIVE.`.

    What each timeout covers, precisely. A task's own deadline
    (`taskDeadline`, two minutes per round its engine can loop through) starts
    when a worker takes the task, so waiting in this runner's queue is never
    counted against it. A round's client timeout (`localRoundTimeout`, five
    minutes) starts when its request is sent and covers everything until the
    answer's headers arrive, which includes any time the request waits in the
    SERVER's queue. That wait cannot be told apart from the server's own work
    on a non-streamed answer, so it is not subtracted: the property held is
    that this runner adds nothing to that queue beyond `-local-parallel`
    requests. A server shared with other clients, or a `-local-parallel` above
    the requests the server answers at once (Ollama's `OLLAMA_NUM_PARALLEL`),
    puts requests back in its queue and the timeout counts that wait.

    `-only <id>` that leaves nothing to run now says that task's own reason:
    `nothing to run: task <id> was refused: <its Verdict>` when the run priced
    it and refused it, and `task <id> is not among the open tasks this run
    priced` when it is done, blocked, in another sprint or on another engine
    (`nothingToRun`). Without `-only` the run says every open task was
    refused or is on a subscription and to run without `-live` to see why.

    The token count. The request this was raised from said a server counts
    only freshly evaluated prompt tokens, so a cached prompt under-reports.
    Measured 2026-10-08 against Ollama 0.40.0 on loopback, that is not what
    this version does: a repeated prompt reported 1570 prompt tokens both
    times, with `prompt_tokens_details.cached_tokens` 1569 inside the count
    and not subtracted from it, and the runner's own requests reported 2946
    and 2964 with 0 and 1076 cached. What did under-report was a prompt
    longer than the server's context window: the server cut it and reported
    what it kept, 229 for a conversation of 4309 tokens (4309 measured by the
    same server with a larger context), 2050 for a single message of about
    4280, and 2050 for the runner's own first-round request (2946 tokens)
    grown by one 160-row tool result to a second round of 7814 tokens
    (counted by the same server at a 16384-token context, its own was 4096).
    So the count is bounded where the bound is a fact and not a guess:
    the tool loop re-sends the whole conversation every round, so a round's
    prompt can never be shorter than the previous round's, and on the local
    engine a later round's reported prompt below that is raised to it
    (`deliver.FloorLocalPrompt`, applied in `openAIToolLoop`), with a line
    naming both numbers and the two causes (a context window that cut the
    prompt, or a server that counts only what it had not cached). The raised
    figure is what the token ceiling, the operator's price and the `tool_call`
    event read. On that measured second round it counts 2946 where the server
    said 2050: no longer below the round before, and still 4868 tokens short
    of the 7814 sent, which is the limit stated below. A vendor engine's count is what the vendor bills and is never
    raised.

    Why not the larger bound, one token per byte of the request, which
    invariant 73 uses for a round the server did not measure at all: the
    runner's real requests run about 3.3 bytes per token (9,800 bytes reported
    as 2,946 tokens, measured the same day), so settling every local round at
    its bytes would charge it and count it against `-max-run-tokens` at about
    three times what the server read, on every call and not only the ones
    that under-report. A figure that is three times too high every time would
    be read as a measurement; a floor that is sometimes too low is stated
    here as one.

    What this does not do: the FIRST round of a task has no previous round
    and is counted as the server reports it, so a first prompt cut by the
    context window is counted at what the server kept; a later round cut
    below its own true length but not below the previous round's is counted
    as reported; and a cut prompt means the model answered without the start
    of what it was sent, which this change names on the line it prints but
    does not refuse or block. The context window is the operator's server
    setting (Ollama's `OLLAMA_CONTEXT_LENGTH`, 4096 on the server measured
    here), and the runner's requests for a full packet and the tool catalogue
    can exceed it. The single-shot local call (`deliver.callLocal`, used
    outside the tool loop) has one round and so no floor.
    *(gate: `TestOnAServerThatAnswersOneAtATimeNoLocalTaskIsBlockedWaiting`
    (the incident in miniature: a server that answers one request at a time,
    four local tasks, a round timeout shortened to 500 ms through
    `localRoundTimeout`),
    `TestLocalParallelSetsHowManyLocalTasksRunAtOnce`,
    `TestVendorEnginesStillRunFourAtOnce`,
    `TestAVendorTaskIsNotHeldBehindTheLocalQueue`,
    `TestWaitingForALocalSlotIsNotCountedAgainstTheTasksDeadline`,
    `TestLocalParallelIsValidatedBeforeTheStoreOpens`,
    `TestOnlyATaskThatWasRefusedSaysItsOwnReason`,
    `TestOnlyATaskThatIsNotOpenSaysSo` (`tools/run/local_parallel_test.go`);
    `TestALocalRoundIsNeverCountedBelowThePreviousRoundsPrompt`,
    `TestALocalRoundThatReportsMoreThanThePreviousIsTakenAsReported`,
    `TestAnOpenRouterRoundIsNotFloored` (`tools/run/local_prompt_floor_test.go`);
    `TestFloorLocalPrompt` (`internal/deliver`). @measured `go test
    ./tools/run -run 'TestOnAServerThatAnswersOneAtATime|TestLocalParallelSets|TestOnlyATask|TestALocalRoundIsNeverCounted'
    -count=1` 2026-10-08 against `eeee11e` with only the test seams added
    (`localRoundTimeout`, `taskDeadline` and an unread `LocalParallel`
    field): "2 of 4 local tasks were blocked waiting in a server that answers
    one at a time (the server saw 4 at once)", each blocked task "did not
    answer: no answer in time (context deadline exceeded (Client.Timeout
    exceeded while awaiting headers))"; "handed 4 local requests at once with
    -local-parallel 3, want 3"; "nothing to run: every open task was refused,
    is on a subscription, or does not match -only" for both `-only` tests;
    and "the token ceiling counted 3269, want 6040". The vendor-width, the
    vendor-not-held and the slot-deadline tests passed there too, because the
    old single queue of four held those three properties already; they are
    guards against a change that breaks them, each with its own `fail` case.
    `TestLocalParallelIsValidatedBeforeTheStoreOpens` and `TestFloorLocalPrompt`
    were red by compile, the flag and the function being new. Ten `fail` and
    two `pass` cases in `gates-have-teeth.sh`; the two existing `blocked
    meanwhile` cases had their anchors re-indented, the worker body having
    moved out of a goroutine literal, without changing what they plant.)*

85. **A month from the address bar is a bound parameter, never text in a
    query.** The team, desk and service pages break spend down by month, and
    the month comes from `?period=`. Six call sites in `internal/web/drill.go`
    and `internal/web/service.go` wrote it into the SQL by concatenation
    (`substr(day,1,7)='`+period+`'`). That was safe only because `s.period`
    hands back nothing but a month the store already holds, a check in a
    different function that nothing tied to these queries. Now all six call
    `periodBreakdown`, whose statement (`periodBreakdownQuery`) binds both the
    filtered value and the month as parameters. The two column names are the
    one part still written as text, since a column cannot be a parameter;
    they come from the code, and the builder refuses any name outside the
    four a page breaks spend down by (`team`, `source`, `service`,
    `category`). The month check in `s.period` is unchanged and still decides
    which month a page shows; it is no longer what keeps a quote out of SQL.
    *(gate: `TestAHostilePeriodIsAValueNotSQL` (six hostile months handed to
    the builder directly, with the month check out of the way: an `OR`
    widening, a `UNION`, a `DROP TABLE`, a bare quote, a NUL; each must
    return nothing, raise no error and leave the table whole),
    `TestABreakdownReadsOnlyTheNamedPeriod`,
    `TestABreakdownRefusesAColumnItWasNotWrittenFor` in `internal/web`.
    @measured `go test ./internal/web -run 'TestAHostilePeriod|TestABreakdown'
    -count=1` 2026-10-08, against the six sites moved onto one function that
    still concatenated: "a hostile period returned 2 rows totalling 10299:
    the period was read as SQL" for `2026-01' OR '1'='1` (another team's
    99.99 shown on alpha's page), 3 rows for the `UNION`, and "database table
    is locked" for the `DROP TABLE`, which reached the engine. Two `fail`
    cases and one `pass` case in `gates-have-teeth.sh`: the month spliced back
    into the statement, the column list dropped, and a reworded comment.)*
    What this does not cover: `monthly` and the other breakdowns still build
    a WHERE clause from a constant string in the code; only values that come
    from a request are held here.

86. **The rightsizing, budget recommendation and SaaS seats readers count
    every refused row but name only the first twenty, and never follow a
    link, naming it instead.** The FOCUS reader already did both (invariant
    78). These three named every refused row, so a file of a thousand bad
    rows built a summary of about 85 KB on the connector page (@measured
    below: 86,931 bytes for the rightsizing reader); two of them passed over
    a link without a word; and the SaaS seats reader kept its own copy of the
    folder walk, which FOLLOWED the link and read the file it pointed at,
    another user's file or `/dev/zero` as readily as an export. Now all four
    folder readers call one walk, `csvFolder` (`internal/connectors/csvfolder.go`,
    over `focusFolder`): regular `*.csv` and `*.csv.gz` files only, each
    passed-over entry named "a symbolic link or not a regular file, not
    followed", and a folder holding nothing but such entries refused with
    their names rather than "no files found". The three readers keep their
    refusals in one type, `refusalTally`, which counts every one and names the
    first `focusRefusalsShown` (20, the FOCUS reader's own bound, reused and
    not restated), per file and across the import, and says "and N more".
    Their file refusals, links included, are bounded the same way.
    *(gate: `TestEveryCSVReaderCountsRefusedRowsWholeButNamesOnlyTheFirstFew`
    and `TestEveryCSVReaderNamesALinkItDidNotFollow` (one table, one case per
    reader: a thousand bad rows and one good; a link beside a file; a folder
    of only a link; twenty-five links), and
    `TestARefusalTallyCountsEveryRefusalAndNamesTheFirstFew` in
    `internal/connectors`. @measured `go test ./internal/connectors -run
    TestEveryCSVReader -count=1` 2026-10-08 before the fix: "the sentence
    names 1000 refused rows, want the first 20" for all three; "the sentence
    does not name the link it skipped: Read 1 file, 1 row." for rightsizing
    and budget recommendations; and for SaaS seats "licences holds 2 rows,
    want 1: the link's target was read", with a folder of only a link
    imported without error and twenty-five links read as twenty-six files.
    Three `fail` cases and one `pass` case in `gates-have-teeth.sh`: the
    bound dropped from the tally, the passed-over names dropped from the
    walk, the walk following a link again, and a reworded comment.)*
    What this does not do: the accepted rows of one rightsizing or budget
    file are still held in memory before they are written, as before; and
    the FOCUS reader keeps its own `focusSummary`, whose bound was already
    the same number and is held by invariant 78's cases.

87. **A unit's name is judged by one function, wherever it is judged.** The
    FOCUS reader (`plainUnitName`, before a row is kept) and
    `crew.ParseUnitTarget` (before a rule for the unit can be stamped) held
    the same rule in two packages: a byte bound, valid text, no control,
    format or line-separating character, no leading formula character. Two
    copies of one rule is how a reader comes to accept a name the rule then
    refuses. Both now call `plainname.Check` (`internal/plainname`, a new
    package both can import), and `plainname.UnitMaxBytes` (128) is the one
    bound both name. Each caller keeps what was its own and nothing else:
    the reader lets an empty unit through (a row nobody attributed) and
    labels its reasons `x_unit`; the unit rule refuses an empty or padded
    name and labels its reasons `allocation.rule's target.unit`. The wording
    each page shows is unchanged, held by the callers' existing tests
    (`TestXUnitIsRefusedUnlessItIsAPlainBoundedName`,
    `TestUnitRuleTargetHostileInputs`).
    *(gate: `TestTheUnitNameRuleIsWrittenOnce` in `internal/crew` reads every
    non-test Go file under `internal/`, `tools/` and `cmd/` and requires the
    rule's formula-prefix line in exactly one, `internal/plainname/plainname.go`;
    `TestCheckRefusesEveryShapeANamePrintedElsewhereMustNotHave` and
    `TestCheckHoldsTheBoundItIsGiven` in `internal/plainname` test the
    function once, directly. @measured `go test ./internal/crew -run
    TestTheUnitNameRuleIsWrittenOnce -count=1` 2026-10-08 before the change:
    "the plain-name rule is written in 2 files
    [internal/connectors/tokenfusefocus.go internal/crew/unitrule.go]". The
    plainname tests were written with the package and are held by their
    cases. Three `fail` cases and one `pass` case in `gates-have-teeth.sh`: a
    second copy planted beside the unit rule's call, the format-character
    check dropped, the bound read one byte loose, and a reworded comment;
    the older `unit rule: a name that opens as a spreadsheet formula is
    accepted` case now plants its fault in `plainname.go`, where the line
    lives.)* What this does not do: it reads source for one distinctive line,
    so a copy rewritten in other words would not be seen; and the other
    printed-text rules (a downloaded cell, invariant 78; an on-behalf reason,
    invariant 58) are different rules and stay where they are.

88. **The example pseudonym a prompt shows the model has a shape no real
    pseudonym can take, and a draft that repeats it keeps it as written.**
    The mode line every masked or aggregates prompt carries said tokens look
    like `team-7f3a`: `team-` and four hex digits, the exact shape of a real
    token, which one team name in 65,536 draws. @measured on the R4 live run
    of 2026-10-07 (masked and aggregates through a local model, the captures
    in that run's private evidence folder): a model copied the example into an
    aggregates draft, where it stayed as a stray token because no team held
    it. Had one held it, re-identification would have written that team's
    name into a sentence about nobody. The example is now
    `deliver.PromptExampleToken`, `team-xxxx`: `x` is not a hex digit, so the
    token pattern never matches it and no name can be issued it, and
    `Reidentify` also passes over that exact string by name, so a later
    widening of the token pattern does not bring the problem back.
    *(gate: `TestTheModeLineExampleHasAShapeNoRealTokenCanTake` (both modes'
    example read out of the mode line itself) and
    `TestReidentifyNeverReadsTheModeLineExampleAsAName` (a real team is
    planted on the example's own spelling, since the key cannot be steered to
    it, and a draft carrying the example beside a real token must come back
    with the example unchanged and the real token re-identified) in
    `internal/deliver`. @measured `go test ./internal/deliver -run
    'TestTheModeLineExample|TestReidentifyNeverReadsTheModeLineExample'
    -count=1` 2026-10-08 before the fix: "the mode line's example
    \"team-7f3a\" has a real token's shape" in both modes, and the planted
    draft re-identified as "Pseudonyms look like data-eng" in both. Two
    `fail` cases and one `pass` case in `gates-have-teeth.sh`: the example
    back to a hex shape; the token pattern widened to admit `x` with the
    guard removed; and the pattern widened with the guard kept, which must
    stay green, so the guard is shown to hold on its own.)* What this does
    not do: a model can still invent a token of the real shape (two such
    appeared in the same run, `team-65f4` and `team-d1b6`); one that happens
    to be a real team's is re-identified as that team, which no example
    wording can prevent.

89. **A call exported twice is counted once, and the copy kept is the one that
    names the credential.** `ai_calls` was append-only and keyed by the file's
    hash and row number, and nothing ever deleted from it. TokenFuse 1.7.0 (its
    own invariant 81) changed where a call refused for identity is filed: an
    export from before it wrote the refused row under the agent id the caller
    claimed, its victim; 1.7.0 writes it under `key:<key_id>` with `x_agent_id`
    empty, and appends two columns, `x_key_id` and `x_block_reason`. An
    operator who upgrades and exports the same trace again drops a file with a
    new hash into a folder that still holds the old one, and every call was
    then counted twice, the victim kept its misattributed refusals beside the
    key's, and every later import re-read both.

    A call now has an identity two exports of the same trace agree on,
    `ai_calls.call_key`, a virtual column SQLite computes from the row (one
    formula, `callKeySQL`): the run, the instant the gateway settled the call,
    the model, both token counts, the amount and whether it was blocked. The
    agent is left out on purpose, because it is the one field 1.7.0 moved.
    After a file is read without error, `supersede` removes other files' rows
    with the same identity when they came from an export no newer than this
    one, and this file's own rows when another file's copy is newer. "Newer"
    is one thing: the file's header carried `x_key_id`, recorded per row as
    `key_id` being NULL (no such column) or text ("" or the key). So an export
    from before 1.7.0 never displaces one from 1.7.0, whichever file the folder
    lists first, and between two exports of the same generation the later file
    read wins, both being copies of the same calls. Rows are only ever
    superseded by another file's rows, so two genuinely separate calls that
    agree on every field of the identity inside one export stay two. The days
    the removed rows were on are re-derived into `charges` and `attribution`
    with the rest, and when anything was superseded the import's sentence
    counts what the store now holds for the files it read, so it does not add
    one call up twice either. An installation that already holds duplicates
    is repaired by its next import, since every import reads the whole folder.

    `x_key_id` and `x_block_reason` are stored (`ai_calls.key_id`,
    `ai_calls.block_reason`, added by `EnsureFocusSchema`), each held to the
    printed-name rule (`plainname.Check`, at most 256 and 64 bytes): both are
    printed on `/ai`; the prompt-data fixture classifies `key_id` as an
    identifier and `block_reason` as plain, and plants a key in every row.
    A row with no agent and no resource id is bad data and
    refused by name, as before, except when the gateway blocked it and
    `x_block_reason` says why: with client keys off a 1.7.0 export files an
    identity refusal under no agent and no key by design, and the import says
    that these are the gateway's refusals, counted by reason, with nobody to
    file them under, rather than listing them as broken rows. They are not
    imported. The import's own sentence now reaches the person who clicked
    Import: `connectors.Import` records it with the time
    (`connections.last_import`, `last_import_result`) and the connector's page
    shows it as "Last import". Before, the web console discarded it and said
    only that the import worked, so none of the above could be read there.
    *(gate: `TestAReExportOfTheSameCallsReplacesTheEarlierRows` (a pre-1.7.0
    export imported, the 1.7.0 export of the same three calls added beside it:
    the calls, the money and the charges are unchanged, the victim carries no
    row, the refusal sits under `key:imposter` with its key and reason, and a
    third import changes nothing), `TestAnOlderExportNeverDisplacesANewerOne`
    (the 1.7.0 file sorts first), `TestTwoIdenticalCallsInOneExportStayTwo`,
    `TestTheKeyAndTheBlockReasonAreKeptWhenTheExportCarriesThem`,
    `TestAGatewayRefusalWithClientKeysOffIsNamedAsSuchNotAsBadData`,
    `TestHostileKeyAndBlockReasonAreRefusedByName` in `internal/connectors`;
    `TestTheConnectorPageShowsWhatTheLastImportRead` in `internal/web`, red
    on origin/main with "the connector page does not show what the import
    read".
    @measured `go test ./internal/connectors -run
    'ReExport|OlderExport|TwoIdentical|TheKeyAndThe|ClientKeysOff|HostileKeyAnd'
    -count=1` 2026-10-08 against origin/main's reader: all six red, the first
    with "the same three calls exported twice are counted twice: {calls:3
    blocked:1 micros:140000 cents:14 charges:1} before the re-export,
    {calls:6 blocked:2 micros:280000 cents:28 charges:1} after" and "the
    victim still carries 1 row(s)". Seven `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: the supersede step skipped; the agent put into the
    identity; the last file read winning; the sentence counting a call twice;
    the key not written; a keys-off refusal reported as bad data; the
    connector page's "Last import" line dropped; and the
    identity's fields reordered, which must stay green.)* What this does not
    do: the dry run (`Test`) supersedes nothing and still counts both copies;
    two exports of two different traces with the same run id (two gateways
    fronting two wires) are told apart only by the model, so two calls on the
    same model settled in the same millisecond with the same tokens and amount
    in two such files would be read as one; and the identity assumes the
    exporter writes a call's instant the same way every time, which a later
    TokenFuse that changed its timestamp format would break.

90. **A credential reads as a credential, a blocked call says why, and no
    page says the gateway reader is missing.** Invariant 89 stores TokenFuse
    1.7.0's `x_key_id` and `x_block_reason`; nothing read them, so `/ai` still
    printed a `key:<key id>` row in the By agent table as though it were an
    agent and labelled every blocked call "reserved amount not carried in this
    export", which is false for a call refused for identity (never forwarded,
    nothing reserved). Three pages and the KPI library also still said that
    naming an agent "needs model calls to carry an agent header through a
    gateway", written before the TokenFuse FOCUS reader existed, and an AI
    anomaly caused by a gateway's agent id linked to `/staff/agent://...`,
    which answers 404 because that agent is not on the crew roster.

    Now `finops.AIByAgent` marks a row whose agent begins `key:` as a
    credential (`IsCredential`) and splits its blocked calls by reason
    (`AgentAIRow.Blocked`, "not in this export" when the row's file carried no
    reason column). `/ai` labels such a row "credential, not an agent", prints
    each row's blocked calls by reason, and says "refused for identity: never
    forwarded, nothing reserved or spent" when every block on the row was
    `identity_mismatch`, keeping the reserved-amount sentence for every other
    reason. A "Blocked, by the gateway's reason" panel counts the month's
    blocked calls per reason with the number of agents or credentials they
    are filed under and what the reason means (`ReasonCount.Meaning`: the
    meaning is spelled out only for `identity_mismatch` and the two budget
    reasons, and every other Breaker reason is named as the gateway names
    it). The By agent intro and the connector's own note say that a call
    refused for identity is filed under the credential. When a month holds
    calls from both kinds of export (`ExportMix`, by `key_id` NULL or not),
    `/ai` says the older ones were settled by a gateway that did not yet count
    a thinking model's reasoning as output or price every listed model at its
    list rate, and that a call re-exported by 1.7.0 from an older trace keeps
    its older settlement, so the note claims only what the export shows. The
    ai-spend packet carries "blocked by the gateway's reason: ...", a sentence
    on what `identity_mismatch` means, each agent line's reasons and
    "[a credential, not an agent]" on a `key:` line; the reason counts are a
    desk-wide figure and stay under `-prompt-data aggregates`. `/ai`'s
    generated-path panel, the agent-attribution KPI's refusal and a
    team-grain AI anomaly now point at the TokenFuse FOCUS export connector;
    a team-grain anomaly on a cloud desk says instead that a cloud bill never
    names the agent. `/anomalies` and an anomaly's page link a caused-by agent
    to `/staff/<name>` only when that name is on the roster
    (`anomalyRow.CausedByStaff`, `Server.rosterNames`), and print it unlinked
    otherwise.
    *(gate: `TestACredentialRowIsMarkedAndItsBlocksCarryTheirReason`,
    `TestBlockedByReasonCountsEveryReasonAndNamesAnOlderExport`,
    `TestExportMixNoteOnlyWhenAMonthHoldsBoth` in `internal/finops`;
    `TestAISpendSectionCarriesTheBlockReason` in `internal/deliver`;
    `TestTheAIPageNamesACredentialAndTheReasonForEachBlock` (assertions scoped
    to the one row they are about), `TestTheAIPageNotesAMonthMixingExportsFromBeforeAndAfter170`,
    `TestNothingSaysNoGatewayReaderExists`,
    `TestACausedByAgentOffTheRosterIsNotLinkedToAStaffCard` (a roster
    analyst's cause must still link) in `internal/web`. @measured the web and
    deliver tests against this branch's base with the product files reverted
    2026-10-08: every assertion red, among them "key:imposter's row does not
    say \"credential, not an agent\"", "/anomalies links the gateway's agent
    id to a /staff card that does not exist" and the packet's missing "blocked
    by the gateway's reason"; the finops tests red by compile ("key.Credential
    undefined"). Eight `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: the credential label dropped; the reserved-amount
    label whatever the reason; the reason panel dropped; the export-mix note
    never shown; a gateway agent linked to `/staff`; the KPI's old sentence
    back; the packet's reasons dropped; `IsCredential` always false; and the
    panel's wording changed, which must stay green.)* What this does not do:
    the meaning of a Breaker reason other than the three named is not
    explained; a pre-1.7.0 row cannot be told to be an identity refusal, so
    it still reads as its claimed agent's block until a 1.7.0 export of the
    same call replaces it (invariant 89); and the export-mix note reads which
    exporter wrote a row, not which gateway settled the call.

91. **The prompt-data setting is shown where a person types, and a refused
    plan-ask says whether it was paid for.** Invariant 70 withholds free text
    from the model under `-prompt-data masked` and `aggregates`, the sprint
    goal included (`PlanPacket` sends `deliver.WithheldFreeText` in its
    place). The setting was printed only in the console's start-up log, so a
    person typing a goal on `/sprint/plan` and asking the supervisor to plan
    it had no way to know the supervisor would never read it. And
    `plan.html` printed "The call was refused" for three different things: a
    refusal before any call (nothing spent), a call that failed at the
    gateway (nothing booked), and a call that was made and paid for whose
    answer then failed `crew.ValidatePlanAnswer`, booked into `plan_asks`.

    `/engines` now has a "What a model is sent" panel naming the mode and
    printing `ActivePolicy().ModeLine()` word for word, saying under masked
    and aggregates that typed text, a sprint goal included, is withheld and
    what the model reads in its place, and that the setting governs the
    console's one call while `costcrew-run` reads its own flag.
    `/sprint/plan` says beside the goal box whether the goal reaches the
    model ("the goal you type is withheld" under masked and aggregates) and
    prints the mode line. `planPageView.AskStage` is `before`, `failed` or
    `answer`, and the page says respectively that nothing was spent, that
    the call was tried and nothing was booked, or that the call was made and
    paid for, with the amount `SettlePlanAsk` booked (`AskCost`).
    *(gate: `TestTheEnginesAndPlanPagesShowThePromptDataMode` (all three
    modes, both pages), `TestAPaidAnswerThatFailedValidationIsNotCalledARefusedCall`,
    `TestARefusalBeforeTheCallSaysNothingWasSpent`,
    `TestACallThatFailedSaysNothingWasBooked` (a local fake gateway answering
    502) in `internal/web`. @measured 2026-10-08 with the product files
    reverted to this branch's base: all four red, e.g. "/sprint/plan does not
    say plainly that the typed goal is withheld under masked" and "a
    refusal before any call does not say nothing was spent". Four `fail`
    cases and one `pass` case in `gates-have-teeth.sh`: the mode dropped from
    `/engines`; the plan page's withheld sentence never shown; a paid answer
    labelled as refused before the call; a failed call labelled the same;
    and the engines note reworded, which must stay green.)* What this does
    not do: it shows the console's own setting, not the one a `costcrew-run`
    invocation used, which only that run's log records.

92. **The typed hint is on the task it informs, and its panel says what was
    sent.** Invariant 76 stores typryx's hint on the anomaly and shows it on
    the anomaly's page; the analyst's task, where the work happens, did not
    show it at all. The anomaly's panel printed neither typryx's answer id
    (the key into typryx's own ledger) nor which fields left, and it printed
    "typryx saw only the fields its triage.anomaly_class template names" on a
    no-hint row too, including one where typryx was unreachable and nothing
    left.

    `typryx.HintAnomalies` now keeps what its egress record already knew on
    the anomaly's row (`hint_fields_sent`, the comma-separated names, never a
    value; `hint_held_back`, the count typryx reported), written by
    `anomaly.SaveHint` under the same guard as the hint (a failure never
    overwrites an answer). `anomaly.HintOf` reads them apart from the rest, so
    a store whose hint columns predate these two still shows its hint, with
    `FieldsKnown` false. The anomaly's panel names the answer id, the fields
    sent and the count held back, says "none: nothing about this anomaly left
    for typryx" when nothing was sent, says "not recorded" for a row from
    before, and prints the "typryx saw only" sentence only for an answer or
    when fields were sent. `/task/{id}`, for a task opened from an anomaly
    with a recorded hint, shows the suggested cause, its probability and
    source, and a link to the anomaly. With typryx off no hint columns exist,
    `HintOf` reads that as no hint, and neither page shows a panel
    (invariant 77). The prompt-data fixture classifies `hint_fields_sent` as
    plain: template field names.
    *(gate: `TestAPassRecordsWhatLeftForTypryx` in `internal/typryx` (an
    answered ask and an unreachable one); `TestTheTaskPageShowsTheHintOnItsAnomaly`,
    `TestTheAnomalyPanelNamesTheAnswerAndTheFieldsSent`,
    `TestANoHintRowWhereNothingWasSentDoesNotSayTypryxSawFields` and
    `TestWithTypryxOffTheTaskPageHasNoHintPanel` in `internal/web`. @measured
    2026-10-08 with `pass.go`, both templates and the task handler reverted:
    the first four red ("fields recorded with an answered hint: known true,
    sent \"\"", "the task page does not show \"A suggestion from typryx\"",
    "the anomaly panel does not show \"<dt>Answer id</dt>...\"", "a no-hint
    row where nothing was sent says typryx saw the template's fields"); the
    fifth holds invariant 77 and passed before and after, which is its job,
    and its own `fail` case below plants the panel with typryx off. Five
    `fail` cases and one `pass` case in `gates-have-teeth.sh`: the task panel
    dropped; the task panel shown with typryx off; the pass not recording what
    left; the "typryx saw" sentence printed regardless; the answer id dropped;
    and the task panel's no-hint wording changed, which must stay green.)*
    What this does not do: it records the field NAMES that left, never their
    values, so the panel cannot show what typryx read; and a hint recorded
    before this change says its fields were not recorded.

93. **The local engine is costcrew-run's, and a local run is measured in
    tokens where money measures nothing.** The console never calls a model the
    organisation hosts (its one call, the supervisor's plan, refuses the local
    engine), yet `/engines` marked that engine "ready" whenever
    `COSTCREW_MODEL_URL` was set in the console's own environment, and its
    setup text named `-model-url` and `-model-name` without saying they are
    `costcrew-run`'s flags or naming `-local-parallel` (default 1,
    invariant 84). The page said "Three answers ... not a list of twelve
    providers" over a catalogue of five families and seven engines, the hire
    and re-brief forms listed raw ids ("claude-cli", "local"), a local task at
    a price of 0 showed "0.00 against a per-task guard" while the run was
    bounded by `-max-run-tokens` and nothing recorded the tokens per task, and
    every live deliverable's mark said "A model wrote this against a real
    key", a self-hosted model and a paid-for assistant included.

    `engines.Engine.RunnerOnly` (true for `local`) makes `Check` report the
    engine as costcrew-run's to decide, naming whether `COSTCREW_MODEL_URL` is
    set here and saying that decides nothing; the page shows "set up where
    costcrew-run runs" for it. The local How text names costcrew-run's three
    flags and `-local-parallel`'s default. The page's sentence counts the
    catalogue (`FamilyCount`, `EngineCount`). The forms offer "Name (id)".
    `costcrew-run` adds each task's tokens to `tasks.live_tokens` and notes
    the run's token ceiling in `tasks.live_token_ceiling` (`recordTokens`,
    on every path a call's tokens are settled on, stopped tasks included; a
    store without the columns is given them by the first run with tokens to
    record, never by a dry run). The task page of a local analyst's task says
    the tokens used, in a run bounded at the ceiling or with none, that no
    vendor bills the engine, and the money line only when the operator's own
    price made it non-zero; any other task shows its tokens beside its money.
    The agent card of a local analyst says the tokens its live work used
    across how many tasks (`crew.LiveTokensBy`). `engines.LiveMarkTitle`
    words the live mark by the author's engine.
    *(gate: `TestCheckReadsTheLocalEndpointFromTheEnvironment` (rewritten:
    it required the old "ready"), `TestTheLocalHowTextNamesCostcrewRunsFlags`,
    `TestLiveMarkTitleSaysWhatWroteIt`, `TestTheCatalogueCountsItself` in
    `internal/engines`; `TestEachTaskRecordsTheTokensItsCallsUsed` in
    `tools/run` (a local run at price 0 against a fake server: the tasks'
    tokens sum to the run summary's 300, each with the 1000000 ceiling);
    `TestTheEnginesPageCountsItsCatalogueAndLeavesLocalToTheRunner`,
    `TestTheHireAndRebriefFormsNameTheEngines`,
    `TestALocalTaskShowsTokensAgainstTheRunCeiling`,
    `TestTheLocalAgentCardShowsTheTokensItsWorkUsed` in `internal/web`.
    @measured 2026-10-08 with the web files reverted: every web assertion red
    (e.g. "a local task at no price shows 0.00 against a per-task guard",
    "the hire form does not name the local engine"); with `live.go`
    reverted, "task 1: 0 tokens against a ceiling of 0"; with `engines.go`
    reverted, the engines tests fail to compile ("set.RunnerOnly
    undefined"). Eight `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: readiness read off the console's environment;
    the How text losing `-local-parallel`; the count written by hand; raw
    ids in the hire form; the tokens not recorded; a local task shown as
    money against a guard; every live mark a real key; the card's tokens
    dropped; and the card sentence reworded, which must stay green.)* What
    this does not do: a task worked before this change has no tokens
    recorded; the ceiling noted on a task is the last run's that worked it;
    and the console still cannot say whether a costcrew-run elsewhere has a
    server configured.

94. **A unit, a team's business unit and a period are each named for what
    they are.** A customer unit (a gateway's `x_unit`, invariant 68's
    showback) has a page at `/team/<unit>`, which said it "has no business
    unit" even after a person stamped the rule that charges it back under
    one. `/teams` listed only the roster's ten teams, so a unit could not be
    found from there, and its column headed "Unit" held a team's BUSINESS
    unit, a different thing from a customer unit. `/team/<name>` said "X
    unit" for the same field. And `/chargeback`'s customer units panel said
    "These are today's figures" over a column headed "Today", while it reads
    the allocation of the month selected.

    The unit's page now names the business unit, who stamped the rule and
    when (`finops.UnitRules`), or says no rule covers it yet and that its
    spend is the showback's "(unruled units)" line. `/teams` has a "Customer
    units" panel (`finops.UnitsOf` over the allocation it already reads, the
    same call `/chargeback`'s panel makes, so the two cannot disagree), each
    unit linked to its page, with a link to the chargeback panel
    (`#units`); its team column and a team's own page say "Business unit".
    The chargeback panel says "These are <period>'s figures as they stand
    now: the live allocation, not a frozen close", under a "<period>, live"
    column.
    *(gate: `TestAUnitsPageNamesTheBusinessUnitItsRuleChargesItUnder` (the
    rule stamped by the owner through the real route),
    `TestTheTeamsPageListsTheCustomerUnitsAndNamesBusinessUnits` (and no
    panel on an estate with no units),
    `TestTheChargebackUnitsPanelNamesItsPeriodNotToday` in `internal/web`.
    @measured 2026-10-08 with the handler and the three templates reverted:
    all three red, among them "a ruled unit's page says it has no business
    unit", "/teams does not contain \"<h2>Customer units</h2>\"" and "the
    chargeback units panel still says its figures are today's". Four
    `fail` cases and one `pass` case in `gates-have-teeth.sh`.)* What this
    does not do: `/teams`' units are the month's live allocation, as the
    chargeback panel's are, not a closed period's frozen figures.

95. **Four sentences on the connector and reconciliation pages say what is
    true.** The reconciliation (invariant 81) matches a model by its exact
    name, so a gateway's alias and the provider's dated id for the same model
    come out as one row over and one row under on the same day, and the page
    did not say so. `anthropic-usage` and `openai-usage` were catalogued as
    `API` connectors, listed on `/connectors` as "api", while the console
    only reads a folder `costcrew-usage` writes (their own `Auth` line says
    so). The TokenFuse connector's path hint offered "or drop the folder on
    this page", which no page accepts. And that connector's page did not lead
    to `/ai`, where what it imported is shown.

    The reconciliation page now says a model is matched by its exact name,
    with the alias and dated-id example, and that the two gaps offset in the
    total. The two usage connectors are `ExportDrop`. The hint asks for "the
    local path on the machine this console runs on". The TokenFuse connector
    page links to `/ai`.
    *(gate: `TestTheReconciliationPageStatesTheExactModelNameLimit`,
    `TestTheUsageConnectorsAreListedAsFoldersNotCalls`,
    `TestTheFocusConnectorPageOffersNoDropAndLinksToTheAIPage` in
    `internal/web`. @measured 2026-10-08 with the three product files
    reverted: all three red, e.g. "anthropic-usage is listed as an API call
    although the console reads a folder" and "the connector page offers to
    take a dropped folder, which it cannot". Four `fail` cases and one
    `pass` case in `gates-have-teeth.sh`.)* What this does not do: the
    reconciliation still does not join an alias to its dated id; it says that
    it does not.

96. **The Anthropic prices the console reserves with are the vendor's list
    rates, and no price row is left marked as never checked.**
    `internal/engines/prices.go` held `anthropic/claude-sonnet-5` at 3.00 /
    15.00 and `anthropic/claude-opus-5` at 15.00 / 75.00 USD per million
    tokens since 2026-08-24, both with the source "@claude, unverified
    against the vendor". Anthropic's own price list says 2 / 10 for Sonnet 5
    (its launch price became the standard price and the rise to 3 / 15
    scheduled for 2026-09-01 did not happen) and 5 / 25 for Opus 5. Both
    guesses were high, the safe direction for a bound, but a worst case two
    to three times the real one refuses tasks a ceiling would have admitted,
    and every figure the runner prints before a live run is read by a person
    as a price.

    The two rows are now 2.00 / 10.00 and 5.00 / 25.00, `Recorded`
    2026-10-13, with the source @measured by `curl -sL
    https://platform.claude.com/docs/en/about-claude/pricing.md | grep -E
    '^\| Claude (Sonnet 5|Opus 5) '` (the "Model pricing" rows; the API lists
    models and not prices, so the page is the source). They are the Claude
    API's global list rates; a regional endpoint or `inference_geo` costs 10
    percent more and is not modelled here. `tools/run/settlement_test.go`
    keeps its literal 3.00 / 15.00: it replays the 2026-09-18 incident with
    the row as it stood that day, and its comment now says so.
    *(gate: `TestTheAnthropicRowsAreTheVendorsListRates` and
    `TestNoPriceRowIsLeftUnverified` in `internal/engines`, expectations
    written by hand from the page. @measured 2026-10-13 against the unfixed
    table: both red, "anthropic/claude-sonnet-5 is priced 3.00 / 15.00 per
    million, the vendor lists 2.00 / 10.00", the same for Opus 5 at 15.00 /
    75.00 against 5.00 / 25.00, and "anthropic/claude-sonnet-5 is still
    marked \"@claude, unverified against the vendor\"". Three `fail` cases
    and one `pass` case in `gates-have-teeth.sh`.)* What this does not do:
    the three OpenRouter rows and the three Bedrock rows were not re-read
    (they are @measured 2026-08-24 and 2026-09-01 and say so); the DeepSeek
    row's `deepseek-chat` is OpenRouter's id, which DeepSeek's own price page
    of 2026-10-13 no longer names; and nothing re-reads a vendor page on a
    schedule, so a row stays true on its date and no other.

97. **An announced decision is judged as a step, the owner alone closes
    it, and no detection pass deletes a raised anomaly.** `@decided
    2026-10-13`: the crew proposes a cost decision and the owner confirms it
    before it lands; the crew does not apply it on its own. The class is
    `driver.announced` in `internal/crew/roles.yaml`, owned by the owner, and
    no role decides it alone. The supervisor's pass carries it to the owner,
    and the apply path refuses a stamp from the supervisor
    (`internal/finops/apply.go`, `applyAnnounced`). Its target,
    `{scope, start, end, daily_cents}`, is decoded strictly and checked by one
    function at save time and again at apply time, so a window the two
    existing driver classes would refuse is refused too. The detector shifts
    the history before the start by `daily_cents`, judges the day by the rule
    it always used, and names the decision and the expected level in the
    finding; a day inside the window that misses is still raised, and so is
    a spike on the same service. A window nothing has landed in gets its own
    forecast line of `daily_cents` times its days, and a frozen forecast's
    basis names the amount. Once a month closes, `finops.AnnouncedEffects`
    measures each announced driver, and the decisions page shows announced
    against measured with the answer's date against the start. A detection
    pass never deletes a raised anomaly.

    Section 11 (after the first live run, `@decided 2026-10-13`) adds three
    rules to the same invariant. A service-level step is split across the teams
    on its desk in proportion to each team's median daily spend over the 28 days
    before the start, in exact integer cents, the remainder going to the largest
    share; each team's series is judged against its own share, never the whole
    step. A decision that names a `team` takes the whole step on that team's
    series alone, and is measured against that team's own spend. A saving (a
    negative step) may not exceed the median daily spend of the service on the
    desk, or of the named team, over the same window: it is refused when saved
    and again when applied, and a saving with no spend to measure is refused.
    An increase is never bounded. The decision page lists each team's share of
    a service-level decision, and states the announced line once. The window
    every one of these medians is drawn from is anchored on the earlier of the
    decision's start and the day after the latest landed day of its service on
    its desk, so a start beyond the data is measured against the newest days
    there are, and a start before the data as before
    (`TestAFutureSavingIsMeasuredAgainstTheLatestLandedDays`, the mutant that
    anchors back on the start is M16). An owner's answer naming a team writes
    that team into the drivers row, through `ApplyAs`, and the detector then
    moves that team alone
    (`TestAnOwnersAnswerNamingATeamWritesThatTeamAndMovesOnlyIt`; the mutant that
    drops the team at apply is M17).
    *(gate: `TestAnnouncedTargetRefusesEveryMalformedShape`,
    `TestAnnouncedTargetSurvivesHostileBytesAcrossSeeds`,
    `TestNoRoleDecidesAnAnnouncedDriverAlone`,
    `TestAnAnnouncedSavingOverItsBoundIsRefusedWhenSaved`,
    `TestAnAnnouncedSavingAtItsBoundIsSaved` in `internal/crew`;
    `TestAnOwnersAnswerOnAnAnnouncedOptionWritesTheDriver`,
    `TestAnAnnouncedOptionWithNoTargetWritesNothing`,
    `TestAnAnnouncedOptionThatBypassedSaveIsRefusedAtApply`,
    `TestTheSupervisorsPassNeverAppliesAnAnnouncedOption`,
    `TestTheSupervisorStampCannotApplyAnAnnouncedOption`,
    `TestAForecastFrozenBeforeTheStepCarriesTheStep`,
    `TestOnceAWindowDayLandsTheMeasuredRateWins`,
    `TestAnnouncedEffectsMeasuresTheStepAfterClose`,
    `TestAMissedMonthNamesTheAnnouncedDriverFurthestFromItsAnnouncementFirst`,
    `TestAMeasuredTeamDecisionReadsThatTeamsSpend`,
    `TestApplyRefusesASavingOverItsBoundWithItsReason`,
    `TestAnOwnersAnswerNamingATeamWritesThatTeamAndMovesOnlyIt`
    in `internal/finops`; `TestAnAnnouncedSavingIsNotRaised`,
    `TestTheSameSavingUnannouncedIsRaised`,
    `TestASavingMuchSmallerThanAnnouncedIsRaisedNamingIt`,
    `TestARealSpikeInsideTheWindowIsStillRaised`,
    `TestAnEarlyFallKeepsItsFindingAndGainsTheHint`,
    `TestTwoAnnouncementsOnOneServiceAddUp`,
    `TestTheRuleStatesTheDayAndTheExpectedLevelOnly` in `internal/detect`;
    `TestAnOldDatabaseGainsTheColumnAndItsDriversReadAsBefore`,
    `TestAnAnnouncedDriverRoundTripsItsAmount`,
    `TestARecurringDriverWritesNoAmount`,
    `TestTheSplitSumsExactlyToTheStep`,
    `TestTheSplitIsProportionalToEachTeamsSpend`,
    `TestASplitAgainstNoSpendAttachesNothing`,
    `TestAnAnnouncedDriverKeepsItsTeam`,
    `TestASavingOverTheMedianSpendIsRefused`,
    `TestASavingAtTheMedianSpendIsAccepted`,
    `TestASavingWithNoSpendToMeasureIsRefused`,
    `TestAnIncreaseIsNotBounded`,
    `TestANamedTeamsSavingIsBoundedByThatTeamsSpend`,
    `TestTheBoundIsTheMedianNotTheMean`,
    `TestAFutureSavingIsMeasuredAgainstTheLatestLandedDays`,
    `TestASavingBeforeTheDataIsStillRefusedForNoSpend` in `internal/estate`;
    `TestTheDecisionPageSaysWhatAnAnnouncedDecisionMeasured`,
    `TestTheDecisionPageStatesTheAnnouncedLineOnceAndShowsTheSplit` in
    `internal/web`; `TestTheServiceLevelSavingThatLandsProportionallyRaisesNothing`
    and `TestATeamNamedSavingMovesOnlyThatTeam` in `internal/anomaly`;
    `TestNothingDeletesARaisedAnomaly` and
    `TestTheDeleteGuardCatchesAPlantedDelete` in `internal/anomaly`;
    `scripts/roles-are-bound.sh`, property 4, which holds the supervisor's
    `hands_to_owner` to the owner-owned classes.)*

98. **A Cloudability drop is the whole month to date, exact, in FOCUS 1.1 and
    laid out the way the ingress reads it, or it is not written.** Until this,
    nothing carried the gateway's agent spend into Apptio Cloudability in
    either direction. `costcrew-cloudability` (`tools/cloudability`, in the
    image) reads the folder the `tokenfuse-focus` connector reads through that
    connector's own reader, `connectors.LoadTokenFuseFocus`, into a scratch
    store removed on exit, so the columns, the refusals and bounds, the exact
    micros (invariant 25) and a call exported twice counted once (invariant 89)
    are the console's, not a second parser's. It writes
    `<out>/<sub dirs>/<vendor>/<YYYYMMDD-YYYYMMDD>/<epoch>/<prefix>-00001.csv.gz`
    and, last, `<prefix>-Manifest.json`, whose `focus_version` is `1.1`,
    `content_type` `CSV`, `compression` `GZIP`, `root_dir` the bucket, and
    `all_report_keys` the data file's path inside the bucket WITHOUT the
    bucket's name (IBM's Custom Data FOCUS ingress documentation, read
    2026-10-13: 1.0 or 1.1, matched exactly; gzipped CSV or Parquet; every
    drop the entire month to date; the epoch folder marks the latest drop).
    Each run writes the whole month again into a new epoch folder. An epoch
    folder that exists, or an epoch at or behind one already there for the
    month, is refused, so a drop never appends to another and never sits where
    Cloudability would not read it; a drop that fails part way removes the
    folder it made.

    The drop is checked before it is written against one table of FOCUS 1.1
    columns (`tools/cloudability/focus.go`, read from tag v1.1 of the FOCUS
    specification's own column and attribute pages): every Mandatory column
    present, held a second time against a separate list so a table that loses
    a row cannot agree with itself; no null where 1.1 forbids one on a Usage
    row; every restricted value in its list; every number, date and key-value
    cell in its format; custom columns last and prefixed `x_`; and no text cell
    that begins as a spreadsheet formula. It is all or nothing: a row the
    reader refused, a file or link it did not read, a Purchase row, a value
    that is not a plain name, a sum that overflows, or a month with no call
    that went through, and no folder is written (exit 1, saying why); a flag
    that would put the drop outside `-out` (a `..`, an absolute or hidden
    segment, a slash in a name, a symbolic link on the drop's path) is refused
    (exit 2, or 1 for the link). It makes no network call and carries no cloud
    SDK; syncing the folder to the bucket is the operator's step, in README.md.

    Decisions, `@claude` 2026-10-13, each a reading of the specification and
    of the gateway's export rather than a measurement:
    - One row per UTC day, gateway unit, agent, model, credential and
      provider. Per-call rows would be millions a month.
    - Money is summed in SQL as exact integer micro-dollars and written as
      that sum to six decimals, so nothing is rounded at all, not even once
      per row: a cent per row would lose up to half a cent on each of a
      month's rows, and six decimals are the gateway's own export precision.
      `BilledCost`, `EffectiveCost`, `ListCost` and `ContractedCost` are the
      same figure, the gateway's settlement at its price book, because it
      knows of no discount. No unit price is claimed: input and output tokens
      are priced differently and the export carries one amount per call.
    - `PricingQuantity` is tokens in plus out (what the gateway priced),
      `PricingUnit` `Tokens`. `ConsumedQuantity` is the calls that went
      through, `ConsumedUnit` `Requests`: 1.1 requires a positive consumed
      quantity on a Usage row, and a call settled at the gateway's fallback
      price (`x_cost_basis` `estimated`) parses no tokens.
    - A blocked call costs nothing and consumes nothing. It is counted in
      `x_BlockedCalls` on its group's row; a group of only blocked calls has
      no row, since FOCUS has no Usage row for nothing consumed, and the
      tool's own output counts those calls.
    - The agent is `ResourceId`, with no `ResourceName` (1.1 forbids a name
      that only repeats an id nobody named interactively). The gateway's unit
      is `SubAccountId` and `SubAccountName`, null when no unit matched.
      `Tags` carry `tokenfuse/agent`, `tokenfuse/model` and, when the gateway
      named them, `tokenfuse/unit` and `tokenfuse/key_id` (1.1 requires a
      provider prefix on a provider-defined tag); the same values are in
      `x_AgentId`, `x_Unit`, `x_Model` and `x_KeyId`, beside `x_Calls`,
      `x_BlockedCalls`, `x_EstimatedCalls`, `x_TokensIn` and `x_TokensOut`.
    - Provider, publisher and invoice issuer are the vendor as the gateway
      names it, which TokenFuse infers from the model name. `ServiceName` is
      `<provider> API`, the console's own name for the same money
      (`deriveCharges`); `ServiceCategory` `AI and Machine Learning`,
      `ServiceSubcategory` `Generative AI`, `ChargeCategory` `Usage`,
      `ChargeClass` null, `ChargeFrequency` `Usage-Based`.
    - `BillingAccountId` has no truthful value in the export, so it is a
      required flag; `BillingAccountName` is null unless given.
    - A value that begins as a formula stops the drop instead of being
      prefixed with an apostrophe the way the console's CSV downloads are
      (invariant 78): 1.1 requires a string to keep its provider's spelling,
      and an agent id altered in Cloudability is worse than no drop.
    - A call's day is the UTC date of its settle instant (`date(ts)`), not
      `ai_calls.day`, which is the date its text carries; TokenFuse writes
      UTC, so the two agree on every export it writes.
    - In the image (invariant 60): a deployment runs it on a schedule beside
      the gateway, on a machine with no Go toolchain.
    - The scratch store and the drop's folders and files are private (0700
      and 0600), like the console's own files (invariant 63).
    *(gate: `TestADropCarriesEachAgentsSpendByUnitTaggedForGrouping`,
    `TestADropHoldsTheWholeMonthToDate`, `TestASecondDropSupersedesAndNeverAppends`,
    `TestADropIsTheSameBytesEveryTime`, `TestTheManifestIsWhatCloudabilityReads`,
    `TestTheReportPeriodRunsMonthToMonthAcrossYearsAndLeapFebruary`,
    `TestEveryMandatoryFocus11ColumnIsFilledHonestly`,
    `TestTheDropValidatorRefusesEachViolation` (21 shapes),
    `TestManySubCentCallsAreSummedExactly`, `TestACallExportedTwiceIsInTheDropOnce`,
    `TestAnOlderExportWithoutTheNewColumnsStillMakesADrop`,
    `TestBlockedCallsAreCountedNotCharged`, `TestHostileInputMakesNoDrop` (16
    shapes), `TestFlagsThatWouldWriteOutsideTheFolderAreRefused` (24 shapes),
    `TestAWriteThatFailsPartWayLeavesNoFolder` (a manifest write made to fail
    through the `createFile` seam) and
    `TestBuildRefusesAnInstantItCannotDateAndATotalThatOverflows` in
    `tools/cloudability`; `TestLoadTokenFuseFocusIsTheConnectorsOwnReader` in
    `internal/connectors`. @measured `go test ./tools/cloudability -count=1`
    2026-10-13 against a stub `run` that wrote nothing, on `origin/main`: the
    first fourteen red, every drop test with "the tool refused to write a drop"
    and the period test with `reportPeriod(2023-02) = "", want
    "20230201-20230301"`; the last two were written after the code they hold
    and were red against it with the cleanup, the undated-call check and the
    total's overflow check each removed by hand ("a drop that failed part way
    left [...costcrew-00001.csv.gz] behind", "a call SQLite cannot date was not
    refused", "a month whose total overflows was not refused"). Seventeen
    `fail` cases and two `pass` cases in `gates-have-teeth.sh`: the bucket's name in
    a report key; `focus_version` 1.0; a mandatory column dropped from the
    table, and from the table and the validator's list; each call, and each
    row, rounded to a cent; a call exported twice counted twice (supersede
    skipped); a drop written into an epoch folder that exists, and behind a
    later one; a drop that fails part way leaving its folder; rows in no
    fixed order; the first of next month taken in; a
    call filed on the date its text carries; a row for a group of only blocked
    calls; a refused row let through; a formula through both checks;
    `LoadTokenFuseFocus` reporting no refused rows. The `pass` cases: the
    export's own name check removed while the validator still stops a formula,
    and a reworded charge description.)*
    What this does not cover: no Cloudability tenant has accepted a drop;
    IBM's documentation does not say whether a report key starts with a slash
    (these do not), how Cloudability groups by a tag key carrying a `/`, or
    whether it reads anything but the newest epoch, so all three are readings.
    `BilledCost` is the gateway's settlement, not the vendor's invoice that
    1.1 defines it against; the console's `/reconciliation` sets the two side
    by side. No FOCUS validator was run: the FOCUS project's own is a Python
    package, and nothing was installed for it. The tool does not compare a
    drop with the one before it, so a folder that lost exports makes a smaller
    drop that Cloudability takes as the month. One data file per drop,
    however large the month.

99. **An amount too large for 64 bits is refused, never wrapped.**
    `money.Parse` and `money.ParseMicros` read the whole part with
    `strconv.ParseInt`, which refuses a value past an int64, and then
    MULTIPLIED it by the scale, which wrapped without a word: measured
    2026-10-13 while writing the drop's hostile-input tests,
    `ParseMicros("18446744073710")` returned 448,384, because 18,446,744,073,710
    million micro-units is 2^64 plus 448,384, so a TokenFuse export carrying
    that `BilledCost` was imported by the console's own `tokenfuse-focus`
    reader as a call worth $0.448384, and `Parse("184467440737095517")` came
    back as 84 cents. Both now go through `scaled`, which refuses a product
    that does not fit, with the bound on the magnitude, so the most negative
    int64 is refused too and every negation downstream of a parsed amount stays
    in range. The cloud FOCUS readers already refused a row over a billion
    before parsing it (invariant 67); the gateway reader and every other
    caller had no such bound.
    *(gate: `TestAnAmountTooLargeToHoldIsRefusedNotWrapped` in
    `internal/money` (five micro-unit and three cent shapes, and the largest
    value of each scale still read), red on `origin/main` with
    `ParseMicros("18446744073710") = 448384 (0.45), want a refusal` among
    eight; the drop's `TestHostileInputMakesNoDrop` carries the same amount
    through the gateway reader. One `fail` case in `gates-have-teeth.sh`: the
    bound removed.)*

100. **A call the gateway forwarded under identity warn mode is marked, with
    its spend, per agent, per team and per run.** With
    `TOKENFUSE_IDENTITY_STRICT=warn` TokenFuse lets a call through when the
    agent id it carries does not belong to the credential that sent it, and
    files the call and its spend under the id it claimed: an admitted, spent
    row like any other. TokenFuse 1.8.0 (its invariant 87) appended
    `x_identity_reason` to the FOCUS export, the identity check's own word
    (`agent_id_not_allowed`, `agent_id_missing`, `unit_chosen_by_agent_id`,
    `key_has_no_unit_binding`, `agent_id_contradicts_proven_chain`), set on
    every row of such a call and on a refusal for identity. Nothing here read
    it, so `/ai` showed a forwarded call exactly as an honest one, under an
    agent nobody proved made it.

    The reader stores it (`ai_calls.identity_reason`, added by
    `EnsureFocusSchema`; NULL when the file's header lacks the column, "" or
    the word when it has it), held to `plainname.Check` at 64 bytes like
    `x_block_reason`; the prompt-data fixture classifies it as plain. A call
    counts as forwarded under warn when it was admitted (`blocked = 0`) and
    carries a finding (`connectors.IdentityWarnedSQL`, the one formula, and
    `focusRow.Warned` beside it), which is what TokenFuse Cloud counts as
    `identity_warned` on a run: a refusal for identity carries the finding
    too and spent nothing, and so does a warned call the Breaker then
    blocked. The supersede rule of invariant 89 counts one more generation: a
    row whose export carried `x_identity_reason` is newer than one whose
    export carried only `x_key_id` (`exportGenerationSQL`), so a 1.7.0 copy of
    the same calls never displaces the 1.8.0 copy and its mark, whichever
    file the folder lists last. The import's sentence counts the forwarded
    calls and what they cost.

    `/ai` says above its tables how many calls and how much spend warn mode
    forwarded this month; the By agent row carries an `identity warn` mark
    and how much of its spend it was; each team row of the price and volume
    table carries the team's count; and a panel, "Forwarded under identity
    warn mode" (`#identity-warn`), lists them by team and by run, largest
    spend first, with the agent ids claimed and the findings
    (`finops.IdentityWarnings`). Forwarded spend stays inside every total:
    it is real spend, marked, never moved. When a month holds calls from an
    export written before 1.8.0 the panel says how many, and that they read as
    honest whether or not they were; it says "no call was forwarded" only for
    calls whose export reports it. The ai-spend packet carries the desk-wide
    count, spend and findings (kept under `-prompt-data aggregates`, a
    desk-wide figure in a closed vocabulary) and each agent line's share.
    *(gate: `TestTheIdentityReasonIsKeptWhenTheExportCarriesIt`,
    `TestAnExportWithoutTheColumnStoresNoIdentityReason`,
    `TestAWarnMarkedExportIsKeptOverAnOlderCopyOfTheSameCalls`,
    `TestHostileIdentityReasonIsRefusedByName` (15 shapes and the inclusive
    bound), `TestTheIdentityReasonColumnIsAddedToAStoreThatPredatesIt` in
    `internal/connectors`; `TestAForwardedUnderWarnCallIsMarkedPerTeamAndPerRun`,
    `TestTheAgentRowCountsItsForwardedCallsInsideItsSpend`,
    `TestAnOlderExportIsCountedAsNotReportingIdentityWarn`,
    `TestWarnGroupsAreOrderedTheSameEveryCall`,
    `TestWarnGroupsBreakTiesOnCallsAndThenTheKey`,
    `TestIdentityWarningsReportsAStoreThatCannotBeRead` in `internal/finops`;
    `TestAISpendSectionNamesTheCallsForwardedUnderIdentityWarn` in
    `internal/deliver`; `TestTheAIPageMarksCallsForwardedUnderIdentityWarn`,
    `TestTheAIPageSaysAnOlderExportCannotTellAWarnedCall`,
    `TestTheAIPageSaysNothingWasForwardedWhenTheExportSaysSo` in
    `internal/web`. Red first on `origin/main` (`f3dee1c`) with the product
    files reverted: the connector tests with "6 row(s) of a 1.8.0 export were
    stored with no identity_reason" (the column did not exist), the rest by
    compile (`IdentityWarnedSQL`, `IdentityWarnings`, `WarnedCalls` undefined)
    or, for the page and the packet, by the missing marks. Nine `fail` cases
    and one `pass` case in `gates-have-teeth.sh`: the finding not written; a
    refusal counted as forwarded; the supersede generation ignoring the
    column; the 64-byte bound lifted; the per-run table emptied; the agent's
    mark dropped; the team flag dropped; the agent row's spend share zeroed;
    the packet's line dropped; and the panel's note reworded, which must stay
    green. Scenarios: `features/identity-warn-is-marked.feature`, seven,
    each bound.)* What this does not do: a reason word TokenFuse adds later is
    stored and shown as written, not explained; a pre-1.8.0 export cannot be
    told to hold a warned call, and the page says so rather than guessing; the
    team is the gateway's `x_unit`, so a call whose unit the identity map did
    not resolve is listed under "no team on the row"; and the Cloud's own
    run counters (`identity_warned`) are not read, because this console reads
    the FOCUS export and makes no call to the Cloud (invariant 64).

101. **A run names every model it used, each one's share of its spend, and
    how it ended.** An agent can change model in the middle of a run, and
    TokenFuse prices each call at its own model (measured on forge
    2026-10-14: Haiku, then Sonnet, then Opus in one run, each priced right).
    The Cloud's runs view, the console that reads it and its copilot name a
    run by its LAST model, and on forge an Opus then Haiku run with 96% of
    its spend on Opus read as a Haiku run. This console had no run grain at
    all: `/ai` grouped by team and model and by agent, never by run.

    `GET /ai/runs` (`Server.aiRuns`, `finops.AIRuns`) lists every run the
    gateway's rows name for the month `/ai` shows, largest spend first, ties
    on the latest call and then the run id (invariant 7): its spend, calls
    and tokens, its first and last call, every model it called in the order
    it first called each, with each model's calls, spend and share of the
    run's spend (`RunModel.Share`: rounded down, so only a model that did all
    the spending reads 100%; one decimal below ten; "<0.1%" for a sliver,
    never 0%; "no spend" when the run spent nothing), a `model switch` mark
    when there is more than one and the last call's model named apart, its
    agents and teams, and how it ended as the gateway's rows show it
    (`RunRow.State`): `killed` when a call was refused with the Breaker's
    `killed`, "stopped by the gateway: <reason>" when its last call was
    refused, "N calls refused, then went on", or "ran"; and its calls
    forwarded under identity warn mode (invariant 100). The header counts
    the runs, those that switched model, those killed and those stopped. The
    page says that the door a call came through is not in the FOCUS export,
    so every run is read from one source. It lists 200 runs and counts the
    rest with their spend; before an import it says there are no runs and
    points at the connector. `/ai` links to it.
    *(gate: `TestARunThatSwitchedModelsListsEveryModelWithItsShare`,
    `TestARunSaysHowItEndedAsTheGatewaysRowsShow`,
    `TestRunsAreListedLargestSpendFirstTheSameEveryCall` (twenty reads of
    the same month), `TestTheShareOfASliverIsNeverReadAsNothing` in
    `internal/finops`; `TestTheRunsPageShowsEveryModelARunUsedWithItsShare`,
    `TestTheRunsPageSaysThereAreNoRunsBeforeAnImport` in `internal/web`, and
    `/ai/runs` on `TestPagesRenderTheSameTwice`'s list. Red first on the
    branch below it: the finops tests by compile (`finops.AIRuns`
    undefined), the page tests with "GET /ai/runs: 404". Eight `fail` cases
    and one `pass` case in `gates-have-teeth.sh`: only the last model kept; a
    share counted by calls rather than spend; a kill not read; the last
    call's refusal ignored; runs listed by id rather than spend; a sliver read
    as nothing; the page's first model dropped; the door sentence dropped;
    and the page's intro reworded, which must stay green. Scenarios:
    `features/a-run-names-every-model-it-used.feature`, six, each bound.)*
    What this does not do: a kill that no later call ran into is not in the
    export and is not shown (the Cloud holds it, and this console does not
    call the Cloud, invariant 64); a run is grouped by its id within one
    month, so a run that crossed a month boundary shows in each month with
    that month's calls; and the order of models is by each one's first call,
    so a run that went back to a model it had left shows that model once,
    where it first appeared.

102. **Each gateway door is named as its own source when the input tells
    them apart, and "one source" is said when it does not.** A TokenFuse
    gateway speaks one wire (`TOKENFUSE_WIRE`), so the OpenAI wire is a
    second gateway with its own address, trace, export and budgets. Measured
    on forge 2026-10-14: a run budget and a unit cap set centrally were each
    spent once per door (1.72x and 1.87x), because two doors are two ledgers.
    The FOCUS export does not say which door a call came through, and
    `/engines` named no door at all, although this console's own calls go
    through `-gateway` or `-gateway-openai` (invariant 54).

    The `tokenfuse-focus` connector takes a second, optional folder,
    `path_openai` (`connectors.OpenAIPathInput`), the OpenAI-wire door's
    export. Every row is stored with the folder it was read from
    (`ai_calls.door`: `main` or `openai-wire`, `connectors.DoorMain` and
    `DoorOpenAI`; NULL on a row imported before the column, read as `main`),
    the import's sentence counts the rows through each door once the second
    folder is set, and one folder set as both doors, by the same path or a
    link to it (`sameFolder`, `os.SameFile`), is refused before anything is
    read, because every call would be named twice. `finops.AIDoors` is the
    month's calls and spend per door; `RunRow.Doors` is each run's, main
    first. `/ai/runs` adds a Door column, a `two doors` mark on a run that
    came through both and a tile counting such runs, and says that such a
    run spent against two ledgers, whenever the month holds more than one
    door; otherwise it says the month was read from one folder, so every run
    is read from one source. `/engines` gains a "Gateway doors" panel
    (`#gateway-doors`): each door this console's own calls can go through,
    with its flag, wire, the HOST it points at (never the path or query,
    `hostOf`) and the engines `deliver.Gateway.RouteFor` sends through it,
    the engines a configured gateway refuses, or that no door is set; and
    where the imported spend came through, per door when the input tells
    them apart, "One source." with the folder it was read from when it does
    not, or that nothing has been imported.
    *(gate: `TestASecondDoorsFolderIsReadAsThatDoors`,
    `TestOneFolderNamesNoSecondDoor`, `TestOneFolderSetAsBothDoorsIsRefused`
    (the same path, uncleaned, and a link), `TestAnUnreadableSecondFolderIsNamedAsTheDoors`
    in `internal/connectors`; `TestARunThroughTwoDoorsNamesBoth`,
    `TestARowFromBeforeTheDoorColumnIsReadAsTheMainFolders` in
    `internal/finops`; `TestTheRunsPageNamesTheDoorsWhenTheInputTellsThemApart`,
    `TestTheEnginesPageNamesEachGatewayDoorThisConsoleCallsThrough`,
    `TestTheEnginesPageSaysOneSourceWhenTheInputDoesNotTellDoorsApart` in
    `internal/web`. Red first on the branch below it: the connector tests
    with "no such column: door" or the second folder ignored, the finops
    tests by compile (`AIDoors`, `RunRow.Doors` undefined), the page tests by
    the missing panel and column. Nine `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: the second folder's rows named as the main
    gateway's; one folder set as both doors read; the same folder reached
    another way not seen; a run's doors not counted; a row from before the
    column read as no door; the runs page's door column dropped; an engine
    listed under a door that does not front it; the whole gateway URL
    printed; "One source." not said; and the doors panel's note reworded,
    which must stay green. Scenarios:
    `features/each-gateway-door-is-its-own-source.feature`, five, each
    bound.)* What this does not do: the door is the folder's, as the
    operator set it, never read from the call itself, so an export put in
    the wrong folder is named as the wrong door; a third door has no folder;
    the identity of a call across two exports (invariant 89) still leaves
    the door out, so two calls on two doors identical in run, instant,
    model, tokens and amount would be read as one; and the doors this
    console's own calls go through are read from its own flags, never from
    the gateways themselves (invariant 64).
105. **A call's cost, real or worst case, is its tokens at their rates rounded
    to the nearest micro-unit, never truncated.** `deliver.ActualMicros` (what
    a call cost: the runner's tool loop and the bench) and
    `deliver.WorstCaseMicros` (what a call reserves: the runner, the bench and
    the console's plan preview) computed `(tokens / 1e6 * P + ...) * 1e6` in
    floating point and truncated it, so a float a hair under the exact figure
    lost a micro-unit: 1,000 tokens in at 3 per million and 500 out at 15 is
    exactly 10,500 micro-units and came back as 10,499. Both now go through
    `tokensAtRates`, the product with no division, rounded once with
    `math.Round`; the reservation and the preview still use the one function,
    so invariant 44 holds unchanged. *(gate: `TestACallsCostIsRoundedNeverTruncated`
    in `internal/deliver`, red on the old formula with "ActualMicros: 1000 in,
    500 out at 3/15: 10499 micros, want 10500", and the same for
    `WorstCaseMicros`; one `fail` case in `gates-have-teeth.sh`, the old formula
    back; scenario `features/a-calls-cost-is-rounded.feature`, bound. Three more
    `fail` cases in the same package pin the task guard, the missing caller and
    the agent id in the header, the tests `coverage_paths_test.go` holds.)*
    What this does not do: a figure is still a float product before the
    rounding, exact for the token counts and the per-million prices this
    console holds; and a settled charge is the gateway's own figure (invariant
    51), which this does not touch.

103. **A fallback-priced amount is shown apart from spend, never inside it,
    and personal data let through is named by kind and count, never by
    value.** TokenFuse prices a call from its price book, and a model the
    book has no price for at its fallback rate (15 / 75 USD per million on
    forge 2026-10-14: `openai/gpt-4.1-mini` 0.00036 for 16 tokens, thirty
    times or more its list price). Its scanner, with
    `TOKENFUSE_DLP_PII=shadow`, finds card, email and phone numbers in a call
    and lets it through. The basis rode TokenFuse's Cloud wire alone and the
    findings its trace alone; tokenfuse#436 (its invariant 109) appends
    `x_price_basis` (`known` or `fallback`, empty on an older row and a
    refusal) and `x_pii_findings` (`pii_card=1,pii_email=2`) to the FOCUS
    export. Read here as optional columns: an export without them reads as
    it always did.

    The reader stores both (`ai_calls.price_basis`, `ai_calls.pii_findings`,
    NULL when the header lacks the column). A basis is held to
    `plainname.Check` at 32 bytes; findings to `checkPIIFindings`, kind=count
    pairs, each kind a lower-case scanner word once, each count a whole
    number from 1, at most 256 bytes, and a refusal of findings never quotes
    the value, which may be the personal data itself. A call is
    fallback-priced when it was admitted and its basis is reported and is
    neither `known` nor `book` (`connectors.FallbackPricedSQL`; a word
    TokenFuse adds later is kept apart the same way, never read as the
    book). `deriveCharges` and `deriveAttribution` leave such a call out of
    the daily ledger, and every per-agent, per-model, per-door and per-run
    spend figure leaves it out too (`finops.spendMicrosSQL`, `RunRow.Cost`),
    so the ledger and the pages agree (invariant 13); the call itself stays
    in `ai_calls`, counted. A call whose basis is not reported (no column, or
    an empty value) is spend as it always was. Both columns count one more
    export generation in supersede (invariant 89), and `LatestRealAIMonth`
    reads `ai_calls` too, so a month of fallback-priced calls only is a month
    of real calls, not the generated estate.

    `/ai` gains a "Fallback-priced" tile and line when there is any, the
    estimate beside each agent's cost, and a "Price basis" panel
    (`#price-basis`): calls and spend priced from the book, the
    fallback-priced calls by basis and model, and "Price basis not reported
    by this gateway version" for calls from an export without the column. It
    gains a "Personal data found and let through" panel (`#pii`): calls,
    kinds and counts, by agent, or that none was let through, or "PII
    findings not reported by this gateway version". `/ai/runs` shows a run's
    fallback estimate beside its spend, a model priced only at the fallback
    rate as "fallback estimate only" with no share, and a run's personal
    data let through. `/reconciliation` marks the part of a gateway sum
    priced at the fallback rate. The ai-spend packet leaves the fallback
    amount out of its total, says how much it was, desk-wide even under
    aggregates, and names the personal data let through by kind and count.
    *(gate: `TestThePriceBasisIsKeptAndAFallbackIsLeftOutOfTheLedger`,
    `TestAnExportWithoutThePriceBasisKeepsEveryCallInTheLedger`,
    `TestAPriceBasisExportIsKeptOverAnOlderCopyOfTheSameCalls`,
    `TestHostilePriceBasisAndPIIFindingsAreRefusedByName` (16 shapes),
    `TestThePIIFindingsAreKeptWhenTheExportCarriesThem`,
    `TestTheReconciliationMarksTheFallbackPricedPartOfTheGatewaySum` in
    `internal/connectors`; `TestTheMonthIsSplitByPriceBasis`,
    `TestAFallbackEstimateIsNeverInAnAgentsOrAModelsCost`,
    `TestARunsFallbackEstimateIsKeptOutOfItsSpendAndItsShares`,
    `TestAMonthOfOnlyFallbackPricedCallsIsStillAMonthOfRealCalls`,
    `TestPersonalDataLetThroughIsCountedByKindAgentAndRun` in
    `internal/finops`; `TestAISpendSectionKeepsAFallbackEstimateOutOfTheTotalAndNamesPII`
    in `internal/deliver`; `TestTheAIPageShowsFallbackPricedSpendApart`,
    `TestTheAIPageSaysThePriceBasisIsNotReportedByAnOlderGateway`,
    `TestTheAIPageNamesThePersonalDataLetThrough` in `internal/web`. Red first
    on the branch below it. Seventeen `fail` cases and one `pass` case in
    `gates-have-teeth.sh`; the cases of invariants 100 and 102 that edit the
    lines this one changed were moved onto the new lines. Scenarios:
    `features/a-fallback-price-and-pii-are-shown-apart.feature`, eight, each
    bound.)* What this does not do: `costcrew-cloudability`'s drop still
    carries a fallback-priced call at the gateway's amount; a pre-#436 export
    cannot be told to hold a fallback-priced call, and the page says so; the
    findings are what the gateway's scanner reports (card, email and phone
    numbers, its documented scope), never more; and the warn-mode figures of
    invariant 100 count a call's billed amount whatever its basis.

104. **The gateway's export folders are an input a launcher sets on the
    command line, read at start and on an interval, and every automatic
    import says what it read or why it read nothing.** The `tokenfuse-focus`
    connector was configured only on its page and read only when a person
    clicked Import, so a launcher could not wire it: on forge 2026-10-14 the
    console ran beside two gateways for a day of agent runs and its AI pages
    never saw a call (stack-single mounts no export into it, and nothing
    could have told it where to look). `-focus-dir` (`COSTCREW_FOCUS_DIR`)
    names the main gateway's export folder and `-focus-dir-openai`
    (`COSTCREW_FOCUS_DIR_OPENAI`) the OpenAI-wire door's (invariant 102);
    `-focus-every` (default 15m, 0 reads once) how often they are read again;
    `-focus-replace-generated` is the launcher's yes to replacing the
    generated estate on the first import that finds real calls.
    `connectors.CheckFocusInput` refuses, before the store opens, a second
    door with no main folder, a folder that is not there or not a folder, one
    folder as both doors, and an interval under a minute (every import reads
    the whole folder). At start the console saves the folders on the
    connector, in place of what its page held (`ApplyFocusInput`), and
    `WatchFocus` imports beside the listener at once and on the interval,
    each outcome in the log; `ImportFocus` records a refused import on the
    connector too ("Not imported (costcrew -focus-dir): ..."), so its page
    says why an automatic import read nothing. Without the launcher's yes an
    installation that still holds the generated estate imports nothing,
    which is invariant 24's refusal kept; with it the replacement is
    journaled under the actor `costcrew -focus-dir`. Without `-focus-dir`
    nothing changes, and the start says the connector is left to its page.
    *(gate: `TestCheckFocusInputRefusesAMisconfiguredLauncher`,
    `TestTheLaunchersFoldersAreReadAndRecordedOnTheConnector`,
    `TestAnAutomaticImportOnTheGeneratedEstateSaysWhyItReadNothing`,
    `TestWatchFocusReadsTheFolderAgainOnItsInterval` in `internal/connectors`;
    `TestTheConsoleReadsTheGatewaysExportFromFocusDir`,
    `TestTheConsoleWithoutFocusDirSaysTheConnectorIsLeftToItsPage`,
    `TestAMisconfiguredFocusDirRefusesToStart` in `cmd/costcrew` (the built
    binary); the four flags and two variables declared in `components.json`
    (`TestEveryFlagEveryBinaryDefinesIsDeclaredAndTheReverse`). Red first on
    the branch below it: the connector tests by compile (`FocusInput`
    undefined), the console's with "flag provided but not defined:
    -focus-dir". Seven `fail` cases and one `pass` case in
    `gates-have-teeth.sh`: the second door's folder not saved; a refused
    import not recorded; the launcher's yes not passed; the interval never
    reading again; one folder as both doors accepted; an interval of seconds
    accepted; the console never starting the reader; and the interval flag's
    help reworded, which must stay green. Scenarios:
    `features/a-launcher-sets-the-gateways-export.feature`, five, each
    bound.)* What this does not do: detection and the board run at start, so
    calls an automatic import reads after the start reach the AI pages and
    the runs at once and the anomaly desk at the next start; every import
    reads the whole folder, so a launcher that writes a full export every
    window grows the work with the folder (writing each window with
    `--from` and `--to`, or one rolling file, keeps it flat); and the
    console mounts nothing itself: a launcher that does not give it the
    folder still gets a console that reads nothing.

106. **Two doors are two traces: a call_key match across the main folder and the
    OpenAI-wire folder is two calls, not one re-export, so `supersede` removes a
    row only when it was read through the same door as the file being imported.**
    `supersede` matched on `call_key` alone, so the same blocked call exported by
    both gateways (same run, instant, model, tokens, amount and block) deleted one
    door's row when the other door's file was read second, and the door counts
    read 1 and 0. Now both WHERE clauses carry `COALESCE(door,'main') = ?3`, the
    importing file's door. *(gate: `TestOneBlockedCallOnEachDoorIsTwoCalls` in
    `internal/connectors`, red on `origin/main` 732b265 with "1 row(s) for one
    blocked call on each door, want 2" in both read orders; one `fail` case in
    `gates-have-teeth.sh` drops the door condition from both clauses; scenario
    `features/two-doors-are-two-traces.feature`, bound.)* What this does not do:
    it does not change the call_key itself, which still excludes the agent (so a
    1.7.0 identity refusal still supersedes its pre-1.7.0 copy within one door).

107. **The teeth shards are a partition of the teeth cases: every case runs in exactly one shard, no shard is empty, and the shard count the workflow starts is the one that was checked.**
    `scripts/gates-have-teeth.sh` runs only shard i of N when `TEETH_SHARD=i/N` is set. The filter is in `scripts/teeth-shard.sh`, which the harness sources and never edits, because bash reads a script as it runs and a rewrite under it would execute the wrong bytes. CI runs eight shards in parallel as the `teeth-shard` matrix, and the job named `teeth`, a required check, waits for them and fails unless all of them passed. Two rules place a case. When `scripts/teeth-shard-plan.tsv` is a plan for this N (its `# shards: N` line), a case goes where the plan says, and a case the plan has no row for falls to the other rule. Otherwise case k goes to shard ((k - 1) % N) + 1. The plan exists because the second rule balances the count of cases and the cases are not alike: with four count-balanced shards the slowest took 21 minutes and the fastest 12 in one run. `scripts/teeth-plan.sh` makes the plan from the seconds each case took in green runs (every green line now ends in its own duration, and a CI log of a run is a valid input), keeps the cases that plant a fault against the same test (package and `-run` pattern) in one shard so the clean run of that test is paid once, and places the groups longest first on the lightest shard. A split is only faster if it is a partition: a case no shard takes is a fault nobody plants any more and the run stays green without it, and a case two shards take is paid for twice. Neither prints a red line. `scripts/teeth-shards-cover-every-case.sh` therefore compares the list each shard would run (`TEETH_LIST=1`) with the full list, and fails on a case in no shard, a case run more than once, or a shard with no case in it. Given no N it reads N from `.github/workflows/ci.yml` and fails when the matrix is not exactly 1..N or `TEETH_SHARD` divides by another total (a matrix that lacks shard 8 of 8 leaves that shard's cases unrun and the `teeth` job green), when the plan is for another N, and when a plan row names a case the harness does not have.
    *(gate: `scripts/teeth-shards-cover-every-case.sh`, run by the `race-bindings` job and by `TestTeethShardsCoverEveryCase` (the workflow's N and the plan) and `TestTeethShardsCoverEveryCaseWithoutThePlan` (five shards, the counting rule) in `internal/manifest`; `TestTheTeethPlanScriptBalancesTheShardsAndKeepsAGateTogether` holds the planner (every case once, a gate in one shard, no shard a tenth over the mean). Teeth, in `gates-have-teeth.sh`: the counting rule with one case in five dropped and with an early case repeated in every shard; the plan giving a case to no shard and to every shard from its own on; the counting rule for a case the plan does not name off by one shard; a plan row naming no case; a plan for another N; the workflow's matrix one shard short and its total divided by another number; the planner splitting a gate across shards and putting every group in the first shard; the gate pointed at a harness that is not there. Pass cases: a reworded comment in the gate, in the workflow and in the planner, and a case the plan does not name, which must still run once.)*
    What this does not do: the plan is balanced by the seconds measured when it was made, and a case added later is placed by its position in the file, which balances the count and not the time, so the plan drifts and `scripts/teeth-plan.sh 8 <logs>` remakes it from a fresh run. The gate says how many cases the plan placed and how many the counting rule did, and does not fail on the second number.

108. **An option tied to an anomaly is judged on the excess the anomaly recorded, and an option whose figure disagrees with that excess is carried to the owner, never applied by the supervisor.** `@decided 2026-10-17`, paraphrased: an analyst's options block is text an injected model can set to anything, so the supervisor's threshold may not read the figure the analyst wrote for an option whose deliverable came from an anomaly. `finops.Supervise` judges such an option on the absolute excess the anomaly's own row holds (`recordedFigure`, the magnitude of a fall, as the money-found KPIs judge it), against `T.anomaly`. It applies the option only when its own figure equals that excess exactly, to the cent: the packet prints the excess as an integer and the analyst copies it, so no rounding sits between them that a tolerance would have to allow for. Any other figure, including none, is carried to the owner, and the decision request says on that option's line that the figure written does not match the recorded excess, and gives both figures (`figureMismatchNote`, beside the contradiction note the pass already writes the same way). An option whose deliverable's task did not come from an anomaly keeps its own figure, as before: no structured counterpart is reachable from it (its target names no row of `recommendations`, `commitments`, `forecasts` or `licences`), so NOT PROVEN below, not guessed at. `ValidateAndSaveOptions` does not refuse a disagreeing option at save time: that would return the whole deliverable to the analyst and hide the disagreement from the owner, which is the one person who can answer it.
*(gate: `TestAnOptionFiguredDifferentlyFromItsAnomalyIsCarriedNotApplied`, `TestTheThresholdReadsTheAnomaliesRecordedExcessNotTheOption`, `TestTheRecordedFigureIsTheMagnitudeOfAnExcessThatFell`, `TestAgreementIsExactToTheCent`, `TestAnOptionWithNoFigureOnAnAnomalyTaskIsCarried`, `TestTheCarriedDecisionSaysWhyItsFigureWasNotApplied` in `internal/finops/supervise_recorded_figure_test.go`, each red against the code before the fix. Four `fail` cases and one `pass` case in `gates-have-teeth.sh` (the agreement check dropped; the signed excess read for a fall; a one-cent tolerance; the reason not written; and a reworded reason, which must stay green). The threshold's own source is not a teeth case: once the agreement check holds, the figure the threshold reads is the recorded excess either way, so swapping the source is an equivalent mutant and no test can tell the two apart. Scenarios: `features/a-figure-that-disagrees-with-its-anomaly.feature`, eleven, each bound; the counts this block carries are measured on this branch with the three commands the Gates block names (1809 -> 1815 tests in 32 packages, 610 -> 615 cases, 613 -> 624 scenarios). Two fixtures in `internal/finops` planted an option on an anomaly with a figure that did not match the anomaly's excess (10,000 cents against 104,000): the helper `plantPostedOptionOnAnomaly`, which the contradiction and second-option tests use, and one option literal in `supervise_analystclass_test.go`. They now carry the anomaly's own excess, which is what an analyst writes; no assertion about what applies or is carried changed.)*
NOT PROVEN, `@claude` 2026-10-17: whether any option NOT tied to an anomaly has a recorded counterpart reachable from it. Read from `internal/finops/apply.go` and `internal/crew/options.go`: the classes the supervisor can select that have an apply side effect are `driver.recurring` (its target has no amount, so no figure counterpart), `forecast.freeze` (it freezes the open period as a whole, and the projection it would be checked against is computed by the freeze itself, so nothing is recorded before it applies), `data.halt` (its figure is none; the desk is in `needs`) and `explainer.publish` (none). The recommendation classes have a recorded-only apply, and their figure names no row. Nothing here keys a counterpart from the option, so none is checked.

109. **Every agent this console names sits under the costcrew path of its trust domain, so one gateway key bound to that path covers the crew and nothing else of the domain.** `@decided 2026-10-18`, paraphrased: a launcher binds the console's one gateway client key to the prefix `agent://<host>/costcrew/*`, and the host stays the deployment's own trust domain, so the record plane keeps sealing the crew's events. `stack.AgentURI` builds every analyst id, and the supervisor's and the detector's, as `agent://<host>/costcrew/<name>`, and every consumer builds through it: the passports, the bus, the gateway's agent header, the on-behalf-of chain (`deliver.OnBehalfOfChain`) and idryx's source tool. `stack.Open` refuses a host whose ids would pass agent-passport's 255-byte cap, and the passport sweep removes only passports under the path. `@claude 2026-10-18`: the supervisor and the detector are included, because the planning call the supervisor makes goes through the same gateway key. `NOT PROVEN, @claude 2026-10-18`: the human operator a bus event credits (a replacement, a stamp) also takes the path, since `Emit` makes every actor's id through one function; separating people from agents would need a second function at each call site, and it is not done here. Passports and bus events written before this change keep their old ids, and the sweep does not remove a departed analyst's passport written under the old form. *(gate: `TestAnalystIDsLiveUnderTheCostcrewPath`, `TestEveryMintedIDAtTheLongestNameIsAPassportURI`, `TestOpenRefusesAHostTooLongForAnAnalystID` and `TestSweepingLeavesOtherAgentsOfTheSameTrustDomainAlone` in `internal/stack/analyst_path_test.go`, and `TestTheOnBehalfOfChainNamesTheAnalystUnderTheCostcrewPath` in `internal/deliver/analyst_path_test.go`. Six `fail` cases and one `pass` case in `gates-have-teeth.sh`: the segment dropped, doubled and moved, the sweep widened to the whole domain, the chain built without the path, the length guard removed, and a reworded comment, which must stay green. Not covered: that a gateway refuses a call under a key not bound to the path, which needs a running gateway and the launcher's identity map, and that the record plane seals the domain's events, which is that repository's own check.)*


110. **The console's defaults fail safe: prompt data is masked unless a person names `full`; a listener another machine can reach is refused unless TLS is in front or plain HTTP there is named; every cookie is Secure on such a listener; and the session key must be a plain file no other account can read.** `@decided 2026-10-17`, paraphrased: the security review of that date asked for defaults that fail safe, and these three were the console's own. Before this, `-prompt-data` defaulted to `full`, so a console nobody had configured sent a model every name, figure and typed goal; `-addr 0.0.0.0:8321` was served as plain HTTP with cookies that were Secure only where this process itself saw a TLS handshake; and `.session-secret` was read whatever its mode, and a read that failed for any reason was taken for "no key yet" and the file overwritten, which signs out every session. Now: (a) `deliver.PromptDataEnvDefault` returns `masked` when neither `-prompt-data` nor `COSTCREW_PROMPT_DATA` is set, and the start log says whether the mode was chosen or is the default; `full` is still one named word away. The process default for code that never calls `ConfigurePromptData` (the tests, and `tools/bench`, which has no flag) stays `full`, because a masked policy needs the pseudonym key from `-data`, which such a process never creates, and a keyless masked policy would tokenise with a key anybody can compute. (b) `cmd/costcrew` refuses to start on an address `web.LoopbackListen` does not place on loopback unless `-behind-tls` is set or `-insecure-http` (`COSTCREW_INSECURE_HTTP`) says plain HTTP there is intended; the refusal names both. On such an address every cookie is marked Secure whatever `-behind-tls` says (`setCookie`, `Server.exposed`), so a browser that reaches it over plain HTTP from anywhere but localhost cannot sign in, and the start log says so. Loopback is unchanged. HSTS is still sent only on `-behind-tls` or a TLS handshake this process saw, never on the address alone. (c) `auth.New` reads `.session-secret` through `readSessionSecret`, which opens it once with `O_NOFOLLOW` (a symbolic link fails the open, and the refusal names chmod 600) and `O_NONBLOCK` (a fifo cannot hold the start), judges the open file and reads the same file. The owner rule is PostgreSQL's `ssl_key_file` rule, the one idryx and mockryx apply: a file this account owns is 0600 or stricter; a file root owns is 0640 or stricter (a Kubernetes Secret mount); any other owner is refused; a file that is not regular is refused; Windows skips the mode and the owner by name. Only a missing file is created, owner-only; a read that fails for any other reason refuses and never overwrites the key. 
*(gate: `TestThePromptDataDefaultIsMasked`, `TestTheEnvironmentStillChoosesFull`, `TestPromptDataSourceSaysWhereTheSettingCameFrom` (`cmd/costcrew`), `TestTheConsoleWithNothingSetIsMaskedAndSaysItIsTheDefault` (`cmd/costcrew`, the built binary), `TestAnAddressAnotherMachineCanReachNeedsTLSOrTheExplicitFlag` (`cmd/costcrew`), `TestLoopbackListenIsOnlyTheLoopbackInterface`, `TestInsecureHTTPEnvDefaultReadsTheEnvironment`, `TestExposedListenerMarksEveryCookieSecureWithoutTheFlag` (`internal/web`), `TestASessionSecretReadableByItsGroupOrOthersStopsTheStart`, `TestASessionSecretThatIsALinkStopsTheStart`, `TestAnUnreadableSessionSecretIsNotReplaced`, `TestTheSessionSecretIsCreatedOwnerOnlyWhenAbsent`, `TestASessionSecretThatIsNotAFileStopsTheStart`, `TestAnOwnerOnlySessionSecretIsReadAsItWas` (`internal/auth`), `TestAFileOwnedByThisUserMustBeOwnerOnly`, `TestAFileOwnedByRootMayBeGroupReadableAtMost0640`, `TestARootRunningProcessJudgesARootFileByTheOwnerRule`, `TestAFileOwnedByAnotherAccountIsRefusedWhateverItsMode`, `TestAFileWhoseOwnerCannotBeReadIsRefused`, `TestWindowsSkipsTheModeAndTheOwner`, `TestANonRegularFileIsRefusedWithChmodNamed`, `TestTheModeIsJudgedOnTheOpenFileNotThePath`, `TestTheRunningAccountIsTheInjectedOne`, `TestAnAcceptedKeyIsReadFromTheFileJudged` (`internal/auth`, the owner rule and the open file, with an injected stat and uid), `TestASymbolicLinkIsNotOpened`, `TestAFIFOIsRefusedWithoutBlockingTheStart` (`internal/auth`, unix), `TestThePromptDataDefaultIsMasked`, `TestTheEnvironmentStillChoosesFull` (`internal/deliver`). Eleven `fail` cases and one `pass` case in `gates-have-teeth.sh`, each planting one of the faults above. Scenarios: `features/safer-defaults.feature`, seventeen, each bound.)*
What this does not do: the owner rule is applied to the open file, and a root-owned key is judged by the owner rule when the console runs as root (PostgreSQL's order); the start refusal cannot see what stands in front of the process, so whether a TLS proxy really is there is the operator's to get right; `-insecure-http` on a non-loopback address lets a browser on plain HTTP from another machine get no session, by the cookie rule and not by a bug; the key check reads the mode at start and does not guard a later `chmod`; a Windows key is not checked for owner or mode, and a Windows symbolic link is followed; and `costcrew-run` takes the same masked default from the shared function, so a launcher that starts it without the flag now sends masked data (stack-k8s's crew CronJob names no `-prompt-data`).


111. **The two required checks, `gate` and `teeth`, are jobs that wait for the jobs doing the work, and are red unless every one of them passed.** `@decided 2026-10-28`, paraphrased: the main workflow was cut from 20 to 32 minutes by running its pieces side by side, on the condition that nothing it proved was removed and no check name branch protection requires was renamed. `.github/workflows/ci.yml` runs `build-lint`, `tests` (every package but `internal/web`), `tests-web`, `race-bindings` and an eight-shard `teeth-shard` matrix beside each other. `gate` needs the first four and `teeth` needs the matrix, each with `if: always()` and a step that fails unless every result is `success`. Both halves are needed. A job neither aggregator lists is required by nothing. An aggregator without `if: always()` is skipped, not red, when a job it needs fails, and GitHub counts a skipped required check as passed. `tests` takes its package list from `go list ./...` with exactly one path removed and refuses to run if that is not exactly one fewer, so a package added later runs without an edit and `go test ./...` is the union of the two jobs. A pull request's run is cancelled by a newer push to the same pull request; a push to main has its own run id for a group and is never cancelled.
*(gate: `scripts/ci-required-checks-wait-for-every-job.sh`, run by `TestTheRequiredChecksWaitForEveryJob` in `internal/manifest`. Four cases in `gates-have-teeth.sh`: a job the gate does not wait for, the gate without `if: always()`, a result the gate never reads, and a reworded step name, which must stay green. Scenarios: `features/the-ci-run-is-shorter-and-proves-the-same.feature`, four, each bound.)* What this does not do: it reads the workflow as text and does not run it, so a step that exits 0 on a failure is not seen, and the required names are the ones branch protection listed on 2026-10-28 (`gate`, `teeth`); a third required check added there would need its own aggregator.


112. **Azure's own bill is read from its FOCUS export, and a month-to-date export's runs count the month once.** `@decided 2026-11-23`, paraphrased: the FinOps console takes real data first, the gateway's spend and an Azure billing reader, before a reserved instance or savings plan adviser. `azure-focus` (`internal/connectors/azurefocus.go`) runs on the cloud FOCUS engine of invariant 67, with three fields of its own spec and no change to the engine's rules for AWS and Google: the minute timestamp of Azure's FOCUS 1.0 dataset (`2024-01-01T00:00Z`), `x_InvoiceId` read when `InvoiceId` is absent (it became a FOCUS column in 1.2), and export runs. Microsoft writes `[YYYYMMDD-YYYYMMDD]/[RunID]/` with a `manifest.json`, and each run of a daily month-to-date export holds the whole month so far (tutorial-improved-exports, read 2026-11-23), so reading every run counts each day once per run. Per period folder, run folders are listed (one holding only its manifest takes part) and every run needs a manifest; only the newest run is read, newest by `runInfo.submittedTime` (a time with no zone read as UTC) and nothing else; a run without a manifest, or with one that is a link, over a megabyte, not JSON or tied, refuses the period by name and the store keeps what it held. Of the newest run only the CSV parts its manifest lists are read, each at the byte count the manifest records; a part missing or of another size refuses the run (a sync still running, a plain CSV cut short), and a file the manifest does not list, or a CSV straight in the period folder, is named and not read. A run is one unit inside its own savepoint, refused whole if a part is refused or if it kept no row at all; once it lands, the store's rows from every other run of that period are removed, which is what makes Azure's default overwrite mode correct too (a new run id each day, the old folder gone from a synced container, its rows still in the store). ProviderName "Microsoft" is an assumption the page does not state, as AWS's and Google's are; `provider_names` replaces it. BilledCost lands, so usage a reservation covered writes no charge and the reservation is a Purchase. A period is known by its full path under the folder, so moving the folder or renaming the export makes a new period: import into a fresh store then. The fixture is the 53 columns of Microsoft's 1.2-preview list, typed by hand from that page. *(gate: `TestAzureCostManagementFocusIsRead`, `TestAnAzureFocus10FileIsReadWithMinuteTimestampsAndXInvoiceId`, `TestTheMinuteTimestampIsAzuresAloneAndTheAWSReaderStaysStrict`, `TestTheAzureReaderIsBuiltAndAsksForAFolder`, `TestOnlyTheNewestExportRunOfAPeriodIsCounted`, `TestTheNewestRunIsChosenByItsManifestNotItsName`, `TestARunReplacedOnDiskReplacesItsRowsInTheStore`, `TestTwoRunsWithoutAManifestAreRefusedNotGuessed`, `TestALoneRunWithoutAManifestDoesNotReplaceTheMonth`, `TestTwoRunsSubmittedAtTheSameInstantAreRefused`, `TestARunMissingAPartItsManifestListsIsRefusedAndTheEarlierRunStands`, `TestARunWhosePartIsShorterThanItsManifestSaysIsRefused`, `TestAFileTheManifestDoesNotListIsNotRead`, `TestACSVDirectlyInThePeriodFolderIsRefused`, `TestARunWithARefusedPartIsRolledBackWhole`, `TestARunThatKeptNoRowDoesNotReplaceThePeriod`, `TestARunWhosePartsHaveNotArrivedKeepsTheEarlierRun`, `TestHostileManifestsAreRefusedByName` (six shapes), `TestRunsOfDifferentPeriodsAreIndependent`, `TestTheDryRunReadsOnlyTheNewestRun`, `TestAManifestTimeWithNoZoneIsReadAsUTC` and `TestRunPrefixesWithUnderscoresAndNonASCIIAreKeptApart` in `internal/connectors/azurefocus_test.go`; red on `origin/main` at `3c4f36d` (Import answered "no live account is connected"), and the second wave, written after a review of the first version, red on that first version. Three are guards that passed on it (the name order, the dry run, the prefixes), each held by a teeth case. Eighteen `fail` cases and one `pass` case in `gates-have-teeth.sh`. Scenarios: `features/azure-focus.feature`, each bound.)*

113. **Demo mode spends nothing.** `internal/auth`'s package rule has always said that in demo mode (`COSTCREW_DEMO`) nobody spends the owner's model budget, whatever their role; until 2026-11-23 nothing held it: the setting printed one line at start. Now every path that can spend or meter honours it: the supervisor's plan-ask (invariant 64) is refused before anything is priced or sent; the cadence switch cannot be turned on (it starts the clock-driven crew, invariant 31), and turning it off still works; typryx is not asked at start (a hosted backend bills per answer, invariant 76); and `costcrew-run -live` is refused before its store is opened. *(gate: `TestDemoModeRefusesThePlanAskBeforeAnyCall`, `TestDemoModeRefusesSwitchingTheCadenceOn` (`internal/web`), `TestDemoModeRefusesALiveRun` (`tools/run`), `TestDemoModeAsksTypryxNothing` (`internal/manifest`, the built binary); each red on the code before it: "demo mode reached the gateway 1 time(s)", "demo mode switched the clock-driven crew on", "a live run in demo mode was not refused by name", "a demo console asked typryx 9 time(s)". Four `fail` cases in `gates-have-teeth.sh`; scenarios `features/demo-mode-spends-nothing.feature`, each bound.)*

114. **An empty export folder is nothing to read, and the yes to replace the generated estate is spent only on real spend.** `@decided 2026-11-23`, paraphrased: a launcher wires the gateway's export folders before any export is written and on machines with no OpenAI-wire gateway, so an empty folder must not stop the main door; and an import must not wipe the generated estate unless real spend arrives. Two faults, found by review of a launcher change, not by a test. `csvFolder` refused a folder with no `*.csv`, and the gateway reader called it for both doors, so an empty `-focus-dir-openai` refused the main door's calls too; the reader now uses `gatewayFolder`, where an existing empty folder is zero files and is named in the sentence ("holds no export yet"), while a missing folder and a folder of links only are still refused, and an import with nothing to read stops before the generated-estate refusal. And `-focus-replace-generated` (or the connector page's box) wiped the generated estate before any file was read; an export whose calls were all blocked or fallback-priced then left `charges` empty, `estate.Seed` seeded the estate again at the next start, and the next import wiped it again. The wipe now happens after the files are read and before the import derives its own charges and attribution, in the same transaction, only when real money arrived: `ai_calls` holds a call admitted and priced from the book (`hasSpend`, the ledger's rule, asked of the whole table, since no real spend has landed while the estate is still there), or this import kept a commitment purchase. Otherwise the calls land, the estate stays, nothing is journaled as replaced and the sentence says the estate was kept. `estate.Seed` refuses to seed a store whose `ai_calls` holds spend by the same rule, and seeds one holding only blocked or fallback-priced calls, which repairs an installation an older build wiped in the loop. The automatic import logs "holds no export yet" apart from an import that read something. The cloud FOCUS readers (invariant 67) still wipe before reading, unchanged. *(gate: `TestAnEmptyOpenAIDoorFolderDoesNotBlockTheMainDoor`, `TestAnEmptyMainFolderDoesNotBlockTheOpenAIDoor`, `TestAnEmptyMainFolderReadsAsNoExportYet`, `TestAMissingDoorFolderIsStillAnError`, `TestReplaceGeneratedKeepsTheEstateWhenNoCallIsSpend`, `TestReplaceGeneratedKeepsTheEstateForFallbackPricedCalls`, `TestReplaceGeneratedStillReplacesOnceSpendLands`, `TestReplacingTheEstateKeepsWhatTheImportDerived`, `TestABlockedImportThenASpendImportReplacesOnce` (`internal/connectors`), `TestSeedDoesNotReseedOverImportedCalls`, `TestSeedReseedsAStoreHoldingOnlyCallsThatWereNotSpend`, `TestSeedStillSeedsAFreshStore` (`internal/estate`); red on `3c4f36d`: "an empty OpenAI-wire folder refused the whole import", "the generated charges went from 19550 to 0 for an export with no spend in it", "Seed wrote 19550 ... over a store that holds imported calls". `TestHostileInput`'s "an empty folder" asserted the defect and was rewritten in place. Seven `fail` cases and one `pass` case in `gates-have-teeth.sh`; scenarios `features/an-empty-export-folder-and-no-spend.feature`, each bound.)*

115. **The Bedrock door is a third gateway door, and the gateway's journal is set beside the AWS bill per agent, door, model and region, with the gap and the bill's lag; the gap is never absorbed.** Asked for in the plan of 2026-12-09 for the agent runs through AWS and Bedrock (homelab, change Z6), paraphrased: read the gateway's export from every door, the Bedrock door's `gateway-bedrock` folder included, read the AWS bill in its CUR 2.0 form with the caller's identity and session tags, and reconcile them per agent, door, model and region, the agent on the bill's side coming from the session tag or, without one, the caller's role. `@claude` 2026-12-09: no `@decided` marker, because the decision reached this branch relayed by another session, not first hand. The door half: `path_bedrock` on the `tokenfuse-focus` connector (and `-focus-dir-bedrock` / `COSTCREW_FOCUS_DIR_BEDROCK` from a launcher, invariant 104) names a third folder whose rows are stored as door `bedrock`; every configured folder is compared with every other, so one folder set as two doors is refused before anything is read (invariant 102's rule, now a loop over `extraDoors`). The bill half: `aws-cur2` (`internal/connectors/awscur.go`) reads a folder of CUR 2.0 files in the GZIP (gzipped CSV) or plain CSV form into `cur_lines`, all or nothing: a missing column, a non-USD row, a cost that is not a decimal or is past a billion, tags that are not a JSON object, an agent tag that breaks the printed-name rule (`plainname.Check`), a bad or inverted time or a ragged row refuses the whole import by file and row, and the store keeps the bill it had. Rows of products other than `product_codes` (default `AmazonBedrock`) are counted and left. A Parquet or zip file, or a link, is named and never opened (`cloudFocusFiles`). Every import replaces the connector's whole bill with what the folder holds now, and a line identical in every field in two files (two export runs of one period, or a sync that kept an old version) refuses the import naming both files, because read together they would count the period twice. It never writes `charges`: the bill is a check on the journal (invariant 80's rule). `ReconcileAWS` reads the journal's unblocked rows of the doors in `gateway_doors` (default `bedrock`; each door may state its region, `bedrock=eu-central-1`, and a door with no region is not matched to the bill's regions by a guess) and the bill's usage lines (`Usage`, `DiscountedUsage`, `SavingsPlanCoveredUsage`), groups both by agent, model and region, names the journal's doors on each row, and keeps every other line type (a credit, tax) apart by type. The bill's agent is the `iamPrincipal/<agent_tag>` tag (default `agent`), else the role of `line_item_iam_principal` named by `role_agents` or written `role:<name>`, else no agent; the bill's model is the last part of a model ARN in `line_item_resource_id`, else the usage type as written, joined to the gateway's name only by `model_map`. Status is invariant 81's tolerance rule (`reconStatus`), applied to the part of the journal the bill can be held to: calls at or after the last hour the bill's USAGE lines cover (a monthly Tax line does not stretch it) are `NotYetBilledMicros`, shown under the journal and left out of the gap and the status, and a row with only such calls is `not billed yet`; with no bill read, no call is billed. `LagHours` is how far a row's last call is ahead of that hour, and the window carries the same figure for the journal's latest call. A door with no region stated never shares a key with a bill row, even one whose region is empty. The page `/reconciliation/aws` and the CSV `/export/reconciliation-aws.csv` (agent, model and region as text columns through `writeCSV`, invariant 78) are read-only and create no table. What the AWS pages say and do not say is pinned in the reader's header with the URLs read on 2026-12-09: the IAM principal column, the `iamPrincipal/` prefix and the export formats are AWS's words; the snake_case line item column names, the JSON form of a map column in CSV and where a Bedrock row names its model are `@claude`, and a wrong guess refuses the file by name instead of reading as zero. *(gate: `TestTheBedrockDoorsFolderIsReadAsTheBedrockDoors`, `TestTheBedrockDoorAloneBesideTheMainFolderIsNamed`, `TestTheBedrockFolderMayNotBeAnotherDoorsFolder`, `TestTheLauncherSetsTheBedrockDoorsFolder`, `TestTheAWSBillIsSetBesideTheGatewaysJournalByAgentDoorModelAndRegion`, `TestAGatewayCallTheBillHasNotReachedIsNotBilledYetWithItsLag`, `TestOnlyTheDoorsThatReachAWSAreReconciled`, `TestAModelTheBillNamesOnlyByItsUsageTypeIsMappedOrKeptApart`, `TestTheBillFolderIsTheBillAndAReimportConverges`, `TestARefusedBillKeepsTheBillAlreadyRead`, `TestHostileBillsAreRefusedByName` (ten shapes), `TestALinkOrAParquetFileInTheBillFolderIsNamedNotRead`, `TestTheBillsDryRunWritesNothing`, `TestTheBillsSettingsAreReadStrictly`, `TestAnUnreadBillReconcilesAsNotBilledYet`, `TestABillsMonthlyLineDoesNotStretchItsCoverage`, `TestCallsTheBillHasNotReachedAreKeptApartFromTheBilledPart`, `TestTheSameBillLineInTwoFilesIsRefused`, `TestDiscountedUsageIsUsage`, `TestADoorWithNoRegionDoesNotMatchABillRowWithNoRegion` in `internal/connectors` (the last five written after a Fable 5.2 review of the first version found the coverage, the partly billed row, the doubled delivery and the empty region, each red on that version); `TestTheAWSReconciliationPageShowsTheJournalBesideTheBill`, `TestTheAWSReconciliationCSVKeepsAFormulaAsText`, `TestTheAWSReconciliationBeforeAnyImportSaysSo`, `TestAViewerReadsTheAWSReconciliation` in `internal/web`, and `/reconciliation/aws` on `TestPagesRenderTheSameTwice`'s list; red first by compile (`undefined: ReconcileAWS`, `BedrockPathInput`) and, for the page, by `GET /reconciliation/aws: 404`. Twenty-one `fail` cases and one `pass` case in `gates-have-teeth.sh`, each run locally against its test before it was added: blocked calls counted, every door reconciled, a credit counted as usage, the not-billed-yet rule removed, the lag never measured, a Tax line stretching the coverage, calls the bill has not reached counted in the gap, two deliveries both read, a door with no region matched, discounted usage kept apart, the role map and the agent tag and the model map ignored, a second import adding the bill again, a non-USD row read, the agent tag let past the printed-name rule, the Bedrock rows named as another door's, the Bedrock folder allowed to be the OpenAI-wire one, the launcher's Bedrock folder allowed to be the main one, the page dropping the agent and the CSV's total carrying the journal as the bill; the `pass` case rewords the page.)* What this does not do: it reads Parquet only once a dependency for it is decided (none is in `go.mod`), so the export must be created with the GZIP format; it does not call AWS; the bill is a day per usage type, so an agent is matched over the window and never call by call; and the gateway's export carries no region, so the region of a door is the operator's statement on the connector.

116. **An AI-desk anomaly's triage carries the gateway's own signals, so a runaway agent, a change of price, a misconfiguration and a key used from a new source can be told apart; they decide nothing, and wherever names may not go they are counts.** Asked for in the plan of 2026-12-09 for the agent runs through AWS and Bedrock (homelab, the J6 scenario), paraphrased: the console names the cause of a jump in spend, and the agent, within seconds rather than the hours a cloud budget takes, and the classes it must tell apart are a runaway agent, a stolen key (the same key from a new source), a misconfiguration and a change of price. `finops.SignalsFor` reads `ai_calls` for the anomaly's own series (its team, and the provider whose service is `<provider> API`, exactly as `deriveCharges` built it) over the anomaly's day and the `SignalBaselineDays` (28) before, and reports: calls and tokens per call against the baseline; agents with at least `RunawayMinCalls` (10) calls at or above `RunawayFactor` (3) times their own average day, the average taken over the days since the agent first called in the window, and agents new on the day with their calls and spend; models whose blended unit price per million tokens moved by `PriceMoveBP` (10%) or more while the output share of the tokens held within `OutputShareBP` (one point), so longer answers at unchanged rates are not a change of price, a model charged nothing before and something on the day as a move from nothing, and models new on the day; calls the gateway blocked; a known key used through a door it never came through, or by an agent it was never used by while it was one agent's key (a key two agents already shared is a crew key, invariant 109, and a new agent on it is a hire), refused calls included and counted; keys new on the day, unless the agent's baseline came from an export without the key column; and calls carrying the gateway's identity finding. The volume, token and price figures read the anomaly's series only: a blocked or fallback-priced call (invariant 103) is counted apart, and the calls are aggregated in SQL, not held in memory. Every named list is bounded at `SignalListMax` (10) with the rest counted. The analyst's packet carries it as a section after the anomaly (`spendSignalsSection`), with a guide to which signal reads as which class; under `-prompt-data aggregates` the section is `SpendSignals.Summary`, counts that name no agent, key, model, team or door, and under masked the packet's own mask covers the names, the gateway's key among them (`ai_calls.key_id` joined the masker's sources as kind `key`: the gate found it unmasked the moment the fixture planted one). typryx's `triage.anomaly_class` template reads only `anomaly` and `recent_changes`, so the AI desk's anomaly line carries the same counts; the offered vocabulary (invariant 76) is unchanged and still names nobody. A cloud desk's anomaly, or a day the gateway recorded nothing for, gets neither, so a console with no gateway data sends exactly what it sent before (invariant 77). *(gate: `TestARunawayAgentIsAboveItsOwnBaselineAtTheSamePrice`, `TestAnAgentJustUnderThreeTimesItsBaselineIsNotFlagged`, `TestAChangeOfPriceIsFlatVolumeAtAnotherUnitPrice`, `TestAPriceMoveUnderTenPercentIsNotFlagged`, `TestAMisconfigurationIsANewModelOrFarMoreTokensPerCall`, `TestAKeyUsedFromANewSourceIsNamed`, `TestTheKeysOwnAgentThroughANewDoorIsANewSource`, `TestAKeyNeverSeenBeforeIsNotAKeyFromANewSource`, `TestSignalsReadOnlyTheAnomalysTeamAndServiceAndLeaveBlockedCallsOut`, `TestNoGatewayRowsIsNoSignals`, `TestTheSummaryCountsAndNamesNobody` in `internal/finops`; `TestAnAIAnomalysPacketCarriesTheGatewaysSignals`, `TestUnderAggregatesTheSignalsAreCountsAlone`, `TestACloudAnomalysPacketCarriesNoGatewaySignals` in `internal/deliver`, and the section on `sectionHeaders`, so invariant 70's gate reads it in every mode over a fixture that now plants the signals (`promptfixture.plantSignals`); `TestAnAIAnomalysLineCarriesTheSignalCountsAndNoNames` in `internal/typryx`; red first by compile (`undefined: finops.SignalsFor`) and, for the packet and the line, by the missing section and counts. A review of the first version found ten defects, each now held by a test in `internal/finops/spend_signals_review_test.go` that was red on that version (a crew key read as stolen on a hire, an agent hired days ago or with one call a month ago read as a runaway, fallback-priced calls inside the series, a new agent in a loop without its volume, longer answers read as a change of price, a model that was free skipped, a refused call on a stolen key not read, a keyless baseline making every key new, unbounded lists) and `TestThePacketsSignalListsAreBoundedAndANewAgentCarriesItsVolume` in `internal/deliver`. Twenty `fail` cases and one `pass` case in `gates-have-teeth.sh`, each run locally against its test before it was added: the runaway and price thresholds moved off their edge, blocked calls counted, another team's calls read, a key from a new source not named, a key with no history read as a known one, names sent under aggregates, typryx's line left without the counts, the gateway's key left unmasked, and one per review defect; the `pass` case rewords the guide.)* What this does not do: typryx's own template has no class for a stolen key (its options are expected_growth, runaway_agent, misconfiguration, price_change and unknown), so typryx can only call one misconfiguration or unknown; the class is the analyst's to name from the section, and a template option for it is typryx's change to make; the export carries no source address, so "a new source" is a new agent or door for the key, not a new network; and a dated price change (the price book's own dates) is seen only as a moved unit price, not by its date.

117. **A second seeded estate, the meridian bank, is chosen at start and held to the scenario it is built from; the default estate is unchanged by it.** `@decided 2026-12-13`, paraphrased: a demo of the stack shows one organisation across its consoles, so this console can be started on the bank the other consoles are filled from (eleven units, twelve teams, 235 agents), every page filled and every total reconciling with that scenario. `-estate meridian` (or `COSTCREW_ESTATE`) is read once, before anything is seeded; `world.Use` swaps the world package's variables and `Use("")` restores the default snapshot exactly. The scenario is embedded (`internal/world/meridian.json`). The AI desk is fitted so each team's December month to date is the sum of its agents' and each unit's closed October and November are the scenario's to the cent, with the shared AI platform at 6.2% of usage on its own rows; the cloud desks are scaled to the scenario's monthly spend per provider. CC-A-1207 (the reference agent's step on 2 December) and CC-A-1205 (the cache incident of 5 December) are planted events stored under those names (`anomaly.idFor`) and attributed to their agents. The gateway export for the open month (`world.GatewayCalls`, written once by `connectors.SeedEstateCalls` when the estate is first built) adds up per agent to its month to date and per team and provider, day by day, to the AI desk's generated line, so deriving the ledger from it moves nothing the detector scored; the reference agent is exported run by run, other agents as sampled runs plus one row a day for the rest. A store records the estate it was built from (`estate_meta`) and refuses to start under another (`estate.CheckName`). Closed months, routines on the board (`crew.SeedRoutines`) and the planted findings' handler (`ai-spend-watch`) are seeded only for an estate that has them. The bank's series vary by a fixed week rhythm and a flat draw a seventh of four weeks of their own growth wide (`quietNoise`), and the fitted AI months join by one smooth polynomial: the default estate's triangular draw, at a bank's size, cleared the 50.00 floor daily and the first build reported 229 findings; the queue is now 16 over fourteen months, each found at 06:00 UTC the morning after its day (`history.DateSeededFindings`) and triaged as the bank's own record says (`history.bankDecision`: explained in the scenario's words, a few accepted, two dismissed with the plan as the reason, three open). A business outcome feed per month and unit (`business_outcomes`, `finops.SeedOutcomes`, `finops.OutcomesByUnit`) gives the cost-per-outcome KPI a real denominator and moves unit economics to walk; without it, as in the default estate, the KPI keeps refusing. *(gate: `TestTheDefaultEstateIsTheSameBeforeAndAfterASwap`, `TestMeridianEveryTeamsDecemberAISpendIsItsAgentsMonthToDate`, `TestMeridianClosedMonthsAreTheScenariosUnitSpend`, `TestMeridianCloudDesksAreSizedToTheScenario`, `TestMeridianBudgetsAreTheScenarios`, `TestMeridianWindowAndCrew`, `TestMeridianGatewayCallsAddUpToEveryAgentAndTheLedger` (`internal/world`), `TestMeridianPlantedEventsAreScored` (`internal/detect`), `TestMeridianPlantedFindingsKeepTheirNamesAndTheirAgents` (`internal/anomaly`), `TestBusinessOutcomesMakeCostPerOutcomeComputable` (`internal/finops`), `TestTheMeridianEstateIsBuiltAndHeldToTheScenario` (`cmd/costcrew`, the binary from an empty folder). Five `fail` cases in `gates-have-teeth.sh`: the step's excess spread over the whole team, the shared platform at another rate, a planted finding under its generated id, unit economics left at crawl with outcomes connected, and the bank estate back on the triangular draw. Scenarios `features/a-second-estate-a-bank.feature`, each bound.)* The gateway export carries no cache columns, so the scenario's cache read and write split is not on the AI pages.

## Decisions that have no gate yet

Written here so that "it holds" and "something holds it" stay different
sentences.

- **Whether a new section's text is data or typed text is decided by the
  person who writes the section, and the gate only sees it if the fixture
  holds a marker in it.** Invariant 70 withholds free text section by section
  (`ActivePolicy()` is read where each is built), and the mask scrubs every
  name the store holds from whatever a section prints. A new section that
  prints typed text out of a column already classified as plain or generated
  would pass `TestNoRealIdentifierLeavesInMaskedOrAggregatesPackets`, because
  the gate looks for the markers `internal/promptfixture` plants in the
  columns it calls free, and for the identifiers it calls identifiers. A new
  COLUMN cannot slip through (`TestEveryTextColumnIsClassified` fails on one
  nobody has classified); a new use of an old column can. *(not enforced:
  nothing reads a section's source and asks which column its text came from.)*

- **`internal/web` is not run under the race detector, and the reason is
  measured, not assumed.** CI runs `-race` on crew, stack, anomaly and
  manifest ("where it is cheap"). Measured 2026-09-16: one web test takes
  0.8 s clean and 14 to 16 s under `-race`, and the profile is not the
  test's own code: `modernc.org/sqlite`'s transpiled C under the race
  runtime's `checkptr` and `__tsan` instrumentation (schema creation per
  test), with scrypt a distant second (a race-only cut of the scrypt work
  factor changed nothing, measured the same day). 858 web tests at that
  cost is more than three hours, so a race run of the web suite did not
  finish in 40 minutes locally. What that leaves unproven: a data race
  inside the HTTP handlers under concurrent requests. What bounds it: the
  handlers share state through the store, whose own package is race-tested,
  and no web handler starts a goroutine of its own (grep `go func` under
  `internal/web`: none in non-test code). A cheaper race run of web would
  need a memory store behind the same interface, which is a design change,
  not a test change.

- **Money is integer cents.** `money.Cents` is an `int64` and `Float()` exists
  only for presentation. *(not enforced: nothing stops a new float from being
  summed, and `TestFloatSumIsNotOrderIndependent` demonstrates why that
  matters rather than preventing it.)*

- **The agent-event stream is never fabricated.** Nothing derived is written
  into it: the card's history panels read the BOARD instead, because that
  stream is read by trailryx, heraldyx and idryx, and several hundred
  reconstructed lines with months-old dates would arrive at the end of an
  append-only record as though they were new. *(not enforced.)*

- **A viewer reads the account list and is served no controls.**
  `@decided 2026-08-23`, when asked directly: the account list stays. The list is not
  a secret in a console where everyone with an account is a colleague. The
  CONTROLS are gated (`TestWhatAViewerCanRead`); the reasoning for showing the
  list is a decision, not an invariant.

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


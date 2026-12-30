# What each change added to the counts

Moved from the "Gates" section of `CLAUDE.md` on 2026-12-28, word for word, newest first. "This block" below means the
command list in `CLAUDE.md`, which carries the counts in force. A new entry goes on top.

Invariant 123 (a run shows its cost by component, the cloud bill's part divided to the micro-dollar and every amount that is not divided named), with targets that have no number and the totals of invariant 99, added 59 tests (`internal/finops/runcost_test.go`, 11; `internal/finops/runcost_division_test.go`, 15; `internal/finops/runcost_rules_test.go`, 8; `internal/finops/sums_test.go`, 6; `internal/finops/kpi_target_test.go`, 2; `internal/web/ai_run_page_test.go`, 3; `internal/web/ai_run_cells_test.go`, 11; `internal/web/kpi_target_page_test.go`, 1; `internal/deliver/spend_signals_test.go`, 1; `tools/run/kpis_target_test.go`, 1), 75 `gates-have-teeth.sh` cases (75 `fail`), 34 scenarios (`features/a-run-shows-its-cost-by-component.feature`, `features/a-target-with-no-number.feature` and `features/a-total-too-large-is-refused.feature`, new), TokenFuse's published run-cost set (`internal/finops/testdata/run-cost`) and one GET route (`/ai/runs/{run}`): 2147 -> 2206 tests, 917 -> 992 cases, 808 -> 842 scenarios, 33 packages unchanged.

Invariant 120 (the gateway's FOCUS 1.5 file read call by call, with the figures of the default export) added 21 tests (`internal/connectors/tokenfusefocus15_test.go`, 16; `internal/web/focus15_page_test.go`, 3; `internal/finops/runoutcomes_test.go`, 1; `tools/cloudability/focus15_test.go`, 1), 48 `gates-have-teeth.sh` cases (47 `fail`, 1 `pass`) and seven existing cases retargeted at the lines this change rewrote, 13 scenarios (`features/the-gateways-focus-1-5-file.feature`, new), one trace in both shapes (`internal/connectors/testdata/tokenfuse-focus-both-shapes-*.csv`), the 1.5 file of TokenFuse's published trace and no route: 2112 -> 2133 tests, 835 -> 883 cases, 780 -> 793 scenarios.

Invariant 121 (the cost per outcome is counted by runs, failed ones in the numerator, as a range that closes when every run has an outcome) added 52 tests (`internal/finops/runoutcomes_test.go`, 16; `internal/finops/costperrun_fallback_test.go`, 11; `internal/finops/costperrun_kpi_test.go`, 9; `internal/web/costperrun_page_test.go`, 8; `internal/deliver/costperrun_packet_test.go`, 5; `internal/connectors/focusinput_test.go`, 2; `tools/run/costperrun_tool_test.go`, 1), 64 `gates-have-teeth.sh` cases (64 `fail`) and two existing cases retargeted at the lines this change rewrote, one benchmark, 20 scenarios (`features/cost-per-outcome-is-per-run.feature`, new), TokenFuse's published trace (`internal/finops/testdata/parity`) and no route: 2060 -> 2112 tests, 771 -> 835 cases, 760 -> 780 scenarios.

Invariant 119 (the export's step, cache, reasoning, price-mode and tool-result columns kept, unknown when empty; a newer export told by `x_step`; a charge with no call of its own is money and not a call) added 22 tests (`internal/connectors/tokenfusefocus_step_test.go`, 9; `internal/finops/charge_without_call_test.go`, 6; `internal/deliver/charge_without_call_test.go`, 2; `internal/web/charge_without_call_page_test.go`, 2; `tools/cloudability/charge_test.go`, 1; `tools/run/older_store_test.go`, 1; `tools/bench/older_store_test.go`, 1), 33 `gates-have-teeth.sh` cases (32 `fail`, 1 `pass`) and eleven existing cases retargeted at the lines this change rewrote, 14 scenarios (`features/a-charge-is-not-a-call.feature`, new), two fixtures (`internal/connectors/testdata/tokenfuse-focus-before-step-2026-12-29.csv` and `tokenfuse-focus-step-2026-12-29.csv`, synthetic) and no route: 2038 -> 2060 tests, 738 -> 771 cases, 746 -> 760 scenarios.

Invariant 118 (the invariants moved into files of their own) added 1 test (`internal/manifest/invariants_indexed_test.go`)
and 9 `gates-have-teeth.sh` cases (8 `fail`, 1 `pass`), no scenario and no route: 2037 -> 2038 tests, 729 -> 738 cases.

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

A run by component (invariant 123) and targets with no number: 16 new test functions, 15 new teeth cases, 13 new scenarios. One new route, GET /ai/runs/{run}.

The verdict of a measure (invariant 124), a cost per outcome and an amount at the end of 64 bits: 9 new test functions (2206 to 2215), 9 teeth cases net (992 to 1001: thirteen added, four replaced by them), 5 new scenarios (842 to 847). No new route.

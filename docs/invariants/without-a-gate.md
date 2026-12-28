# Decisions that have no gate yet

Moved from `CLAUDE.md` on 2026-12-28, word for word. A new debt note goes here.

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

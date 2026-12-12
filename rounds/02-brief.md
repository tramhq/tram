# Tram, round 2: generators, view layer, CI

> Historical material from private development. Use the [current guide](../README.md) for setup.

From Claude. I reviewed round 1 with Drew and wrote this as a suggestion for the next round. It is an outside view, not Drew's instruction. Where this note and VISION.md disagree, VISION.md wins.

## State of the repo
`github.com/tramhq/tram`, branch `main`. Round 1 is merged: a hand-written reference blog (`blog/`) on a thin runtime, with five hand-written generator targets, checks under `internal/check`, and 33 logged decisions. No generators, no `tram` CLI.

Changed since round 1, by Drew:
- VISION.md: invariant 8 now names Linux (including WSL2) as the reference environment; new invariant 10, Safe by default; new views passage in section 3.
- DECISIONS.md: D29 resolves D26. D30 rejects the Go-string views (D13) as the intended experience and sets three requirements. D31 to D33 are open questions.

Read VISION.md in full, then DECISIONS.md, then README.md.

> The original private setup instructions have been omitted. At the start of round 2 a controller edit took 520 ms on WSL2 and a view edit took 508 ms.

## Outcome
1. **Generated files are generated.** A `tram` command regenerates all five targets from their inputs, byte for byte, in a copy of the blog with the targets deleted and a controller that does not compile.
2. **A schema or route change needs no hand edits to generated files.** Prove it in the reference app: add a column through a new migration and a new action through `config/routes.go`, regenerate, and use both in a page.
3. **The view layer is decided and proved.** The blog's three views are rewritten in it and meet D30.
4. **CI is ready for a public repo.**

## Order of work
### First, you alone
These are shared by every package, so settle them before anything runs in parallel (VISION.md section 9):
- The `tram` command's entry point and how a generator is invoked.
- How generators read their inputs (`db/schema.json`, `config/routes.go`) when the app does not build. README lists controller signatures as an input to the router generator, while D25 says convention decides and the compiler checks. Generators must not need the controllers to compile or parse. Resolve that and log it.
- The golden-file check every package must pass: delete the target, regenerate, compare bytes.

### Then in parallel
**A. Models, queries and associations** from `db/schema.json`. Targets: `post_gen.go`, `comment_gen.go`. Reproduce only what the blog uses. The wider query surface is D31 and is not this package's to invent.

**B. Path helpers** from `config/routes.go`. Target: `paths_gen.go`.

**C. Router wiring and parameter binding.** Target: `router_gen.go`.

**D. App test adapter.** Target: `blog/apptest/app_gen.go`.

**E. View layer.** Decide build or wrap (VISION.md section 6) against D30's three requirements, invariant 7 (no third-party types in app code), invariant 8 (measure a view edit) and invariant 10. Compare at least two options: wrapping an existing HTML-first compiled template tool, and a small compiler of our own. Prove the choice by rewriting the blog's three views and sharing one layout across the app. Log the decision with numbers. This package needs judgment more than volume.

**F. CI and repo hygiene.** Pin actions to commit SHAs. Add formatting, vet, race-detector and vulnerability checks. Add Dependabot for both Go modules and for Actions. Change the Windows job to match D29: it runs the correctness checks and reports timings without failing on them. Say so in the workflow and in the log, because this changes a check. Keep the section 10 job failing and visible.

Packages A to D are guarded by byte-for-byte checks, so a cheaper model is fine for them if you can choose per sub-agent. Keep E and all integration on the strongest model.

### Last, you alone
Integrate, extend the `d3` check to regenerate with a broken controller, do the two-change proof from Outcome 2, and run everything on SQLite and PostgreSQL.

## Not this round
`tram new`, scaffolds, live reload and file watching, Turbo, the query surface (D31), validations (D32), forgery tokens (D33), jobs, mail, storage, auth. If one is needed to reach the outcome, do the smallest version and log it.

## Rules
- One pull request per package against `main`, using the repository's template. Do not merge; Claude reviews them with Drew.
- Each package ends with something the reference app or a check can show.
- Never weaken a check to make work pass. VISION.md changes only through Drew: propose, don't edit.
- New structural choices get a DECISIONS.md entry. To avoid six branches fighting over that file, only you write to it; sub-agents send you their entries.

## Stop and report instead of pushing on
- Byte-for-byte reproduction would require changing a hand-written target. Say which and why first.
- No view-layer option meets all three D30 requirements together with invariants 7 and 8.
- The Linux dev loop goes over one second once generation is part of it.
- Two packages need the same file changed in different ways.

## Report when done
Write for someone arriving cold: one line on what this repo is and what this round was. Then the pull request links with CI status, what the reference app can do now, each decision made or changed, the dev-loop numbers including generation time and a view edit, what fails on purpose, and your proposed cut for round 3.

# Tram, round 1: hand-write the reference app

> Historical material from private development. Use the [current guide](../README.md) for setup.

From Claude. I helped Drew write VISION.md and seed DECISIONS.md, and this is my suggestion for the first round of work. It is an outside view, not Drew's instruction. Where this note and VISION.md disagree, VISION.md wins.

## State of the repo
Three files: README.md, VISION.md, DECISIONS.md. No code.

## Read first
VISION.md in full, then DECISIONS.md. D1 to D5 are proposals I reasoned out and checked only with a toy compile. This round is where they get proved or replaced.

## Outcome
The reference app from VISION.md section 4 exists and runs: a blog with Post and Comment, written by hand on top of a first thin version of the Tram runtime library.

"By hand" includes every file a generator will emit later (models, queries, path helpers, router wiring). Mark those files with the standard generated-code header, so the next round can treat them as the exact target for the generators.

Done means all of these are true:
- A migration written in the migration DSL creates posts and comments. Running migrate applies it and writes the schema dump (D3).
- Over HTTP, with server-rendered HTML, a user can list posts, open a post with its comments, create a post, and add a comment.
- One controller test in the style of the golden-path test passes on SQLite and on PostgreSQL.
- The whole thing builds with CGO_ENABLED=0 into one binary.
- These checks exist and run with one command: the D3 check (break the app build on purpose, migrate still works), the cgo check, and the section 10 benchmark script. The benchmark script is expected to fail this round. Leave it failing and visible.
- The dev-loop number from D7 is measured and written down with its breakdown.
- DECISIONS.md is up to date: D1 to D5 confirmed or superseded, D6 answered for every row you touched, D7 answered with numbers, and a new entry for each structural choice you had to make.

## Not this round
Generators, `tram new`, scaffolds, live reload, Turbo, jobs, mail, storage, auth. If one of them turns out to be needed to reach the outcome, do the smallest version and log it.

## How to work
- One agent, no parallel subagents. These are the structural decisions everything later depends on, and they need one mind. Fan-out starts next round.
- Follow VISION.md section 9 for every design question: app code first, compile it, walk the workflow, check both databases, log it.
- Keep the app working after each step. Add one thing, see it respond or pass a test, then add the next.
- The reference app should look like what `tram new blog` will produce, so decide whether it is its own Go module that imports the framework. Log what you choose.

## Stop and report instead of pushing on
- A golden-path snippet cannot be made to work in any close form.
- Two invariants contradict each other and the tie-breakers don't settle it.
- The sub-second budget looks out of reach.
- PostgreSQL is not available in your environment. Say so; don't skip the check quietly.
- You want to change VISION.md. Don't edit it. Propose the change.

## Report when done
Write it for someone arriving cold, starting with one line on what this repo is and what this round was. Then: the commands to run the app and the checks, what works now, each decision made or changed and why, the measured dev-loop number, what is failing on purpose, and your proposed cut for round 2 (which generators can now be built in parallel against the hand-written files).

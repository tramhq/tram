# Contributing to Tram

Thanks for your interest. Tram is at a very early stage, and most of its code is written by AI coding agents working under one maintainer's direction. The design is still moving, so the rules below are stricter than they will be later.

For a suspected vulnerability, follow the [private reporting instructions](SECURITY.md). Keep security reports out of public issues and pull requests.

## Read these first

* [Test the blog from source](REFERENCE.md#test-the-blog-from-source) to check a fresh checkout on SQLite.
* [The roadmap](NEXT.md) shows what works on main and what we’re checking now.
* [The vision](VISION.md) explains the promises and how we make decisions.
* [The decision log](DECISIONS.md) records the alternatives, evidence and limits.

This public repository starts a fresh Git history. Earlier Tram commits, pull requests and CI logs remain private.

## What is welcome right now

* **Bug reports.** Something in the repo does not do what the docs or the reference app say it does.
* **Adoption blockers.** Bring a task that is hard to build, maintain, operate or move to Tram. Tell us what a successful outcome looks like. A public example or invented case is enough.
* **Design feedback.** A decision in `DECISIONS.md` that looks wrong, or a case the vision does not cover. Name the section or decision number you are talking about.
* **Questions.** If the vision or a decision is unclear, that is a bug in the docs.

Open an issue for non-security reports, feedback and questions. Remove credentials and personal data from examples and logs.

## Pull requests

Review [what works on main](NEXT.md), open an issue and wait for a reply before writing code. Describe the outcome and how someone else could check it in the [blog](blog/) or a small reproducible exercise.

## Rules for every change

These apply to people and to agents.

1. **Decide the way the vision says.** Follow `VISION.md` section 9, and log each design decision in `DECISIONS.md` with the part of the vision it follows from.
2. **Do not edit `VISION.md`.** It changes only when the maintainer changes it. Propose changes in an issue.
3. **Never weaken a check to make work pass.** If a check is wrong, change it in the open and say why.
4. **Regenerate from source.** [Check the submitted files](REFERENCE.md#check-a-change-before-testing-it) first. Change the input or [the generator](internal/generate/), run the [regeneration command](REFERENCE.md#regenerate-the-app) and include the generated changes for review. Never edit a file marked `Code generated ... DO NOT EDIT.` by hand.
5. **Show the improvement.** Use the blog for everyday app code. For promises about maintenance, scale, upgrades or adoption, show the behavior with a check that can fail. Keep the existing checks passing. See [sections 4 and 13](VISION.md#4-the-reference-app-the-golden-path-executable).
6. **Keep the checks passing.** For a generator change, run `go run ./internal/check test d3 cgo` at the repository root. This checks both modules, broken builds and regeneration. See [checks](REFERENCE.md#checks) for PostgreSQL setup and the full suite.

## Repeated local builds

On Linux, including WSL2, keep the checkout and temporary builds on the Linux filesystem. For a long series of checks, use a temporary build cache. The first build will be cold. Go can still reuse downloaded modules.

```sh
(
  set -eu
  scratch=$(mktemp -d)
  trap 'rm -rf -- "$scratch"' EXIT
  export GOCACHE="$scratch/go-build" TMPDIR="$scratch"
  go -C blog tool tram generate --check
  go run ./internal/check test
  du -sh "$scratch"
)
```

Run the commands from the repository root. The subshell removes its own scratch directory on exit. Finish any extra builds inside it before leaving. Keep work you need to save outside that directory.

## License

Tram’s source is licensed under the [MIT License](LICENSE). By contributing, you agree that your contribution is licensed under the same license.

# Round 1 review

> Historical material from private development. Use the [current guide](../README.md) for setup.

Reviewer: Claude (outside assistant, did not build the round). Reviewed private pull request 1 at `46e4659` on 2026-12-11.

## Verdict

Sound. Merge. The report matched the branch: routes settled, module path `github.com/tramhq/tram` everywhere, `VISION.md` untouched, both on-purpose failures still visible.

## What this review could not do

* It could not run the checks: the review workspace was blocked from downloading Go modules.
* It could not read CI results through its GitHub access.

So "passing" rested on the builder's claim and its CI links.

## What was checked

* All 28 decision entries, against the parts of the vision they cite.
* The route declaration, both view files and the layout, one controller, one model with its generated file, one test, the migration, and both CI workflows, read as a Rails developer would on first contact.
* The repo for the old module path and for local machine paths.

## Findings that needed Drew

1. **Views (D13).** Markup is built from Go strings, and escaping happens only where the author remembers it. The decision followed from the vision as written, so the vision was missing a reason. Outcome: D30, invariant 10, and the views passage in section 3.
2. **Platform scope of the dev loop (D26).** Native Windows missed the one-second budget; hosted Windows runs ranged from 842 ms to 1,198 ms. Outcome: D29, and invariant 8 now names Linux, including WSL2.

## Decisions nobody had logged

* The query API is four finders. The wider surface is undecided. Now D31.
* Validation lives inside controller actions. Now D32.
* Forms post without forgery protection. Now D33.

## Smaller notes

* A decision entry named the maintainer's machine. Reworded before the repo goes public.
* The round's work sat uncommitted on one machine until asked for.

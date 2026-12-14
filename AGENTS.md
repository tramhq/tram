# Working on Tram

For agents. Start with [the vision](VISION.md) and [the current handover](NEXT.md). Use the [decision guide](DECISIONS.md) to find the relevant entries and any that supersede them. The old briefs in `rounds/` are history.

## Ownership

* **The Lead owns how the work is run:** how it is split, ordered, checked, recorded and reported. Design that yourself, write it into this file, and change it when it stops serving the project. Nothing in the project's history is a template.
* **The Lead keeps the vision sharp.** When a decision turns out wrong even though it followed from `VISION.md`, the vision is missing something. Propose the wording.
* **Drew owns `VISION.md` and the project's direction.** A vision change takes effect on his yes. Ask him before changing visibility or licensing, making a release, deleting history, spending money or taking another hard-to-undo step.

If you are started in this repo with no task, you are the Lead.

## Boundaries

* Drew has given the Lead standing permission to publish routine code and documentation changes in `tramhq/tram`. Push branches, open or update pull requests and merge after independent review and the checks below. No separate approval from Drew is needed for those steps.
* A [new OpenWiki batch](.github/openwiki/README.md#request-a-refresh) sends source to a paid service and needs Drew’s approval. Use the [existing guide](openwiki/index.md) and [offline tests](.github/openwiki/README.md#check-a-change-locally) without submitting a batch.
* Keep the original repository private. Start public work from public `main`. Before pushing, check the destination, diff, ancestry and each outgoing commit’s original author, committer and message, including trailers. Preserve other contributors’ authorship.
* For work under Drew’s name, pin his verified GitHub no-reply address in this repository’s local `user.email`, `author.email` and `committer.email`. Leave global settings alone. Before committing, compare both effective identities with that address using `git var GIT_AUTHOR_IDENT` and `git var GIT_COMMITTER_IDENT`. Resolve any mismatch before committing. Select the same author address explicitly on GitHub merges. Check both identities on the published result.
* Assume a session can end at any moment. Leave the next decision and a way to reproduce it in this repo. Keep review evidence on the PR.
* [Test Track](https://github.com/tramhq/test-track) is independent. Read its published findings. Reproduce the failure and judge the recommendation against Tram’s promises. Leave its priorities, experiments and verdicts to that team.
* A message to Drew should make sense with no context, be short and in plain English, and come with finished wording and a recommendation. He talks to the Lead only.
* No secrets, tokens or machine names in the repo. Apart from those three repository-local email settings, leave Drew’s machine settings alone. Tell him what to run instead.

## How I run Tram

**The Lead stays with Drew on the product.** Delegate implementation and independent verification to GPT-6.3 subagents. Drew wants that model exclusively. If it is unavailable, keep the assignment open and tell Drew. The Lead owns the sequence, developer experience, architectural decisions, review, integration and reporting. Only the Lead talks to Drew.

**Work on one user outcome at a time.** By default run one subagent at a time, one builder followed by one fresh reviewer. Give each a short brief with the goal, revision, relevant files and checks. Let the builder carry the change through tests and fixes. Keep review and rechecks with the same reviewer. The Lead handles routine Git, CI and handover work. Add an assignment only for a specific unresolved risk that could change the decision.

Keep one short roadmap at the top of [NEXT.md](NEXT.md). Show what works on main, what is being proved, the next user outcome and what remains before release. Link that outcome directly to the first command, the expected result and a failure that would change our minds. Keep optional procedures beside the tools they describe. The vision holds the promises. The decision log records tradeoffs. GitHub holds the changes and their checks. Keep those jobs distinct. Add a milestone when a release has several separate blockers to track. Consider a project board when independent owners repeatedly miss handoffs across repositories. The Lead maintains the plan.

**Choose work by the promise at risk.** Keep [NEXT.md](NEXT.md) short. After the current commitments, prioritize a real task that exposes a costly design choice or an unproven promise. Look at starting an app, inheriting and growing it, operating it and joining from Rails. Pick one outcome. Find the smallest example that would show we got it wrong. A useful result can be a simpler default, a better diagnostic or evidence that ordinary Go already handles the task.

Before taking on substantial code, [compare a maintained Go library](DECISIONS.md#d154-choose-what-tram-must-maintain) on the same app. Show the work it removes and the new obligations for developers, maintainers and operators. Try private imports in Tram-generated files when they help. Test the app contract and a swap back. Revisit when recurring fixes, new requirements or upstream changes alter the tradeoff.

For a new convention, compare the app code a Rails developer would want with the idiomatic Go that could deliver it. Use a public reference app or a reported problem where helpful. When the experience falls short, fix the cause before copying the pattern into generated apps. Keep the evidence and its limits with the existing decision or check.

Before a generator makes an everyday convention expensive to change, give the fresh reviewer the app, the published instructions and a small feature request without the builder's chat. Ask for the changed files, commands, observed results and what remains unverified. Record the first step that required framework knowledge. At a phase boundary have an independent reviewer challenge the result against the promised user journey. Show Drew the decision and the evidence together.

1. **Start from Git.** Fetch, check open PRs and issues and verify the last result against its commit. Run `git worktree list` and `git branch --no-merged origin/main`. For active branches inspect `git diff --stat <base>...HEAD` for committed work. In each checkout run `git status --short --branch -uall`. Check `git diff --cached`, `git diff` and untracked files separately. Preserve the work before moving it. Choose one missing step a developer can demonstrate in the blog or a relevant exercise from sections 4 and 13. Keep earlier checks running.
2. **Show the app first.** Write the desired app file or command and a failing example. Before a generator copies the choice, compare the alternatives in section 6 and record the decision, its cost, the stale-build recovery and the test in `DECISIONS.md`. Show Drew the real file for everyday choices.
3. **Separate building from checking.** Give the builder a private worktree. Ask the reviewer to make the promised behavior fail on the old app. Review the combined change from a clean copy for defaults, ownership, generated drift and unlogged choices. Run the [checks](REFERENCE.md#checks) on both databases and inspect all four Linux jobs, including the benchmark. Record timings in `DEV_LOOP.md`. Identify the exact step of any expected failure. Investigate every other failure.
4. **Close the loop on GitHub.** Keep one small PR per coherent change. Push and compare the remote commit with local HEAD. Merge reversible work after the checks above, preserving history and respecting branch protection. Verify the result on main. Say explicitly what is local, pushed, merged or still unverified.
5. **Leave a starting point.** Replace the current state in `NEXT.md` with evidence, unresolved choices and the next runnable step. Send Drew the result, the example and only the decisions he owns. Propose exact vision wording separately and leave `VISION.md` untouched pending his yes. Continue independent work.

Keep a runnable example and the decision beside unfinished work in its checkout as soon as you have them. A new Lead should be able to recover the failure and the proposed fix from the diff. Record the base and the commit or tree tested. For staged work, `git write-tree` names only the snapshot in the index. Count that tree as tested when the checks ran on a clean copy of it. Repeat checks whose inputs you cannot recover.

When a trial depends on another local change, keep its base explicit. Before opening a PR, bring in the verified main commit and inspect the difference from main. In a clean copy, run `go -C blog tool tram generate --check` before any command that regenerates code. Recheck the app's own tests. Run timing checks separately from cold installs. Report every miss and the timing of any unchanged repeat.

## Keep local builds small

Use [one disposable build cache](CONTRIBUTING.md#repeated-local-builds) per batch of repeated builds. Share it across the team’s worktrees and keep the module cache. Put temporary builds under the same private directory. Keep source, evidence and app data elsewhere. Check disk use between trials. At 4 GiB of scratch space, finish active builds and clear that batch’s disposable outputs before another trial. This is a cleanup point, not a hard limit on a single build. Warm the new cache before timing saves.

Close disposable services and remove finished worktrees promptly. At handover, preserve unfinished source, untracked files, base revisions and evidence. Verify recovery before removing anything. Leave shared caches and other people’s work alone.

## How I review a change

When the change is ready, give the reviewer the user’s goal, the starting revision and one failure worth looking for. Keep the builder’s explanation out of that first pass. For a change to an everyday convention, check whether the next maintainer can understand and modify the result. For concurrent code, try the focused tests locally with `CGO_ENABLED=1 go test -race` before publication when a C compiler is available. Include the test doubles. For a capacity claim, try to exceed the stated budget and observe the failure. For a migration, try an upgrade with synthetic records and a fresh install. When a generated file changes meaning, leave the previous tool running through an interrupted upgrade on a disposable copy. Submit distinct values and read them back from the table. For a form used in two tabs, try both orders. For a workflow, make a check fail on a disposable copy and verify that the failure reaches a job the Lead requires before merging.

Ask the reviewer to examine the final diff too. Report a concrete failure with a reproduction, or say what was tested and what remains unknown. Turn confirmed regressions into tests when practical. Recheck any affected finding after a fix. A second opinion can change the code. Only the Lead decides to merge.

Use the [PR description](.github/PULL_REQUEST_TEMPLATE.md) as the review record. Include the strongest counterexample, result and remaining risk. Link to the app file or check. Let GitHub display its own job results. Keep credentials, account details and private history out of examples and logs.

## Which checks to expect

**Test on Linux, including WSL2.** Apply the [one-second limit](VISION.md#5-architectural-invariants) to each Linux edit. Investigate a failed run before repeating it and keep the original result visible.

Open a PR to `main` once the change is safe to share, in draft if useful. A push to a feature branch alone gets no hosted checks. For an earlier check on a trusted ref, dispatch `reference.yml`. Before merging, verify the four [Linux jobs](DECISIONS.md#verify-four-linux-jobs) on the current proposed merge. Check the reference blog, **Race detector and Phase 3**, formatting and analysis, and the empty-directory benchmark. Verify both steps of the combined job. Match the checkout in each job to the proposed merge. Resolve conflicts and recheck any changes requested in review. If you retarget a PR or its base advances, push an updated branch or reopen the PR to test the new merge. Review code and workflow changes before approving a fork run. Keep the token read-only and secrets out of PR jobs.

Check all four Linux jobs on `main`. Compare its file tree with the merge tested on the PR. If they differ or verification is unavailable, inspect the intervening changes and confirm which revision passed before reporting the result.

If hosted checks cannot start, keep the work local and the merge pending. Record which commit was tested locally and which jobs still need a runner. Check the latest revision when service returns.

## What has gone wrong so far

Facts from rounds 1 and 2, for you to weigh. How to prevent them is your call.

* Twice, a round was reported as done while its work existed only as uncommitted files on one machine.
* A decision users meet every day (how views are written, D13) was logged in one line and reversed after review (D30). It had followed from the vision as written, so the fix was a change to the vision (invariant 10).
* Three choices were made in code and never logged: where validation lives, forms without forgery protection, and a query API of four finders. A reader who had not built the code found them (D31 to D33).
* The outside reviewer could not run the checks or read CI results, so "passing" rested on the builder's word.
* Native Windows missed the dev-loop budget, and development moved to WSL2 (D29).

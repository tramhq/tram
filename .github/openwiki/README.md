# Maintaining the repository guide

Start at the [existing guide](../../openwiki/index.md). Check claims against the source in your checkout. Reading the guide and testing these scripts work offline.

## Check a change locally

From the root of a Git checkout, run the same offline tests as the [workflow](../workflows/openwiki.yml) with Node.js 24 and Bash. The request plan reads committed files with `git show HEAD`. A source archive alone will fail that check.

```sh
node --test .github/openwiki/{batch,guide,artifact}.test.mjs
```

The tests exercise the request plan, batch handling and artifact checks. They do not submit a batch.

## Request a refresh

**A blank batch ID starts a paid batch. Get Drew’s approval before submitting one.** A refresh sends the [listed source files](guide.mjs) to Anthropic. The workflow runs manually on `main`. Its current plan makes eight requests to Opus 5.5 with Extra High effort (`xhigh`) and a ceiling of 64,000 output tokens per page, including reasoning. It uses the `OPENWIKI_ANTHROPIC_API_KEY` secret.

Save the batch ID from the submission log. If no ID was recorded, check Claude Console for the submission before considering another request. If the run ends after 90 minutes with a batch pending, use **Run workflow** with its saved ID. All request inputs must still match, including the source contents, effort and token limit.

## Review and recover

The workflow saves an artifact. If `main` advances, publication stops and the artifact remains available for review. Retrying cannot change its source revision. If a different error affected only publication and the source revision still matches, rerun the failed job to reuse the artifact. A new paid submission still needs approval.

When the workflow pushes a branch without a PR, use the comparison link in the run summary. For automatic PRs the optional `OPENWIKI_PR_TOKEN` secret takes a fine-grained token limited to this repository with pull request read and write access plus required metadata access.

Start by checking [the quickstart](../../openwiki/quickstart.md) against [the blog](../../blog/). Verify the claims against their sources. A refresh replaces the listed pages, index and evidence metadata, including claim IDs. Keep handwritten notes in separate files. The usual review and [Linux checks](../../AGENTS.md#which-checks-to-expect) apply before merging.

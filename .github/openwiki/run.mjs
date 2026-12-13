import { appendFileSync, writeFileSync } from 'node:fs'
import { setTimeout as delay } from 'node:timers/promises'
import { join } from 'node:path'
import { submit, collect } from './batch.mjs'
import { requests, pagesFrom } from './guide.mjs'

const {BATCH_ID, GITHUB_RUN_ATTEMPT, GITHUB_STEP_SUMMARY, RUNNER_TEMP} = process.env
if (!BATCH_ID && GITHUB_RUN_ATTEMPT !== '1') {
  throw Error('Use Run workflow with the saved batch ID. A rerun cannot create another paid batch.')
}
const jobs = requests()
const ids = jobs.map(job => job.custom_id)
const id = BATCH_ID || await submit(jobs)
if (!/^msgbatch_[A-Za-z0-9_-]+$/.test(id)) throw Error('Invalid batch ID')
const receipt = `Request plan · Opus 5.5 ${jobs[0].params.output_config.effort} · ${ids.length} pages · batch ${id}. To resume, use Run workflow with this batch ID.`
console.log(receipt)
appendFileSync(GITHUB_STEP_SUMMARY, receipt + '\n')

const deadline = Date.now() + 90 * 60_000
while (true) {
  const results = await collect(id, ids)
  if (results) {
    const output = JSON.stringify(pagesFrom(results, ids))
    if (output.includes(process.env.ANTHROPIC_API_KEY)) throw Error('Unsafe batch output')
    writeFileSync(join(RUNNER_TEMP, 'pages.json'), output, {flag: 'wx', mode: 0o600})
    break
  }
  if (Date.now() >= deadline) throw Error('Still processing. Resume with the batch ID above.')
  await delay(30_000)
}

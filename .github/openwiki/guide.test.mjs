import { test } from 'node:test'
import assert from 'node:assert/strict'
import { requests, plan, pagesFrom } from './guide.mjs'

const jobs = requests()
const ids = jobs.map(job => job.custom_id)
test('one independent Opus 5.5 xhigh request per page with a bounded source set', () => {
  assert.equal(new Set(ids).size, plan.length)
  assert.equal(plan[0].path, 'quickstart.md')
  for (const {params} of jobs) {
    assert.equal(params.model, 'claude-opus-5-5')
    assert.equal(params.max_tokens, 64_000)
    assert.equal(params.output_config.effort, 'xhigh')
    assert.equal(params.output_config.format.type, 'json_schema')
    assert.ok(!params.stream)
  }
})

test('sources must belong to the requested page and results must match the inputs', () => {
  const results = new Map(plan.map((page, i) => [ids[i], JSON.stringify({
    markdown: 'Body text. '.repeat(30),
    claims: [{statement: page.purpose, sources: [page.sources[0]]}],
  })]).reverse())
  const pages = pagesFrom(results, ids)
  assert.equal(pages[0].claims[0].evidence[0].resource, 'README.md')
  assert.match(pages[0].markdown, /\(requests\.md\)/)
  const bad = JSON.parse(results.get(ids[0]))
  results.delete(ids[0])
  assert.throws(() => pagesFrom(results, ids), /quickstart/)
  bad.claims[0].sources = ['.env']
  results.set(ids[0], JSON.stringify(bad))
  assert.throws(() => pagesFrom(results, ids), /quickstart/)
})

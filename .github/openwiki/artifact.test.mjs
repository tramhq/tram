import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { mkdirSync, mkdtempSync, renameSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'
import { validate } from './artifact.mjs'
import { plan } from './guide.mjs'

const sha = 'a'.repeat(40)

function fixture(t) {
  const root = mkdtempSync(join(tmpdir(), 'tram-artifact-'))
  t.after(() => rmSync(root, {recursive: true}))
  const dir = join(root, 'guide')
  mkdirSync(join(dir, '.claims'), {recursive: true})
  const write = (name, content) => writeFileSync(join(dir, name), typeof content === 'string' ? content : JSON.stringify(content))
  write('index.md', '# Guide')
  write('.last-update.json', {status: 'complete', gitHead: sha})
  const pages = {}
  for (const {path, sources} of plan) {
    const pageVersion = 'sha256:' + createHash('sha256').update(path).digest('hex')
    pages['/openwiki/' + path] = {gitHead: sha, pageVersion}
    write(path, path)
    const evidence = [{resource: 'repo://' + sources[0], version: 'repo-file-v1:' + pageVersion}]
    write('.claims/' + path.replace(/\.md$/, '.json'), {
      schemaVersion: 1, pageVersion, claims: [{id: 'claim_1', statement: 'Example', evidence}],
    })
  }
  write('.page-manifest.json', {schemaVersion: 1, pages})
  return {root, dir, write, pages}
}

test('only complete guides for the requested revision are accepted', t => {
  const {dir, write} = fixture(t)
  const names = validate(dir, sha)
  assert.equal(names.length, 2 * plan.length + 3)
  assert.deepEqual(names, [...names].sort())
  assert.ok(names.includes('.claims/quickstart.json'))
  assert.throws(() => validate(dir, 'b'.repeat(40)), /revision/)
  write('.last-update.json', {status: 'interrupted', gitHead: sha})
  assert.throws(() => validate(dir, sha), /Incomplete/)
})

test('rejects missing pages and unexpected hidden files', t => {
  const {dir, write} = fixture(t)
  write('.claims/.extra', 'extra')
  assert.throws(() => validate(dir, sha), /unexpected/)
  rmSync(join(dir, '.claims/.extra'))
  rmSync(join(dir, 'quickstart.md'))
  assert.throws(() => validate(dir, sha), /Missing/)
})

test('rejects a linked claims directory even when its contents are valid', t => {
  const {root, dir} = fixture(t)
  const target = join(root, 'original')
  const link = join(dir, '.claims')
  renameSync(link, target)
  symlinkSync(target, link, 'junction')
  assert.throws(() => validate(dir, sha), /directories/)
})

test('rejects incomplete claims and modified Markdown', t => {
  const {dir, write, pages} = fixture(t)
  const {pageVersion} = pages['/openwiki/quickstart.md']
  write('.claims/quickstart.json', {schemaVersion: 1, pageVersion, claims: []})
  assert.throws(() => validate(dir, sha), /claims/)
  write('quickstart.md', 'Edited')
  assert.throws(() => validate(dir, sha), /revision/)
})

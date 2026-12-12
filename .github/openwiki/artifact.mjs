import { createHash } from 'node:crypto'
import { lstatSync, readdirSync, readFileSync } from 'node:fs'
import { isAbsolute, join } from 'node:path'
import { plan } from './guide.mjs'

const sidecar = path => '.claims/' + path.replace(/\.md$/, '.json')
const expected = [
  'index.md', '.last-update.json', '.page-manifest.json',
  ...plan.flatMap(({path}) => [path, sidecar(path)]),
].sort()

// Inspect only the two expected directories. Never follow links from the artifact.
export function validate(dir, sha) {
  const claimsDir = join(dir, '.claims')
  if (!isAbsolute(dir) || !lstatSync(dir).isDirectory() || !lstatSync(claimsDir).isDirectory()) {
    throw Error('Expected real artifact and claims directories')
  }
  const names = [
    ...readdirSync(dir).filter(name => name !== '.claims'),
    ...readdirSync(claimsDir).map(name => '.claims/' + name),
  ].sort()
  if (names.length !== expected.length || names.some((name, i) => name !== expected[i])) {
    throw Error('Missing or unexpected OpenWiki files')
  }
  for (const name of names) {
    const stat = lstatSync(join(dir, name))
    if (!stat.isFile() || !stat.size) throw Error('Expected a nonempty regular file for ' + name)
  }

  const read = name => readFileSync(join(dir, name))
  const json = name => JSON.parse(read(name).toString('utf8'))
  const update = json('.last-update.json')
  const manifest = json('.page-manifest.json')
  if (!/^[a-f0-9]{40}$/.test(sha) || update.gitHead !== sha || update.status !== 'complete' ||
      manifest.schemaVersion !== 1 || Object.keys(manifest.pages).length !== plan.length) {
    throw Error('Incomplete OpenWiki artifact or wrong revision')
  }
  for (const {path, sources} of plan) {
    const version = 'sha256:' + createHash('sha256').update(read(path)).digest('hex')
    const entry = manifest.pages['/openwiki/' + path]
    const data = json(sidecar(path))
    if (entry?.gitHead !== sha || entry.pageVersion !== version || data.pageVersion !== version) {
      throw Error('Page revision mismatch for ' + path)
    }
    const allowed = new Set(sources.map(source => 'repo://' + source))
    const validEvidence = item => allowed.has(item.resource) && /^repo-file-v1:sha256:[a-f0-9]{64}$/.test(item.version)
    const validClaim = claim => typeof claim.id === 'string' && claim.id.trim() &&
      typeof claim.statement === 'string' && claim.statement.trim() &&
      Array.isArray(claim.evidence) && claim.evidence.length && claim.evidence.every(validEvidence)
    if (data.schemaVersion !== 1 || !Array.isArray(data.claims) || !data.claims.length || !data.claims.every(validClaim)) {
      throw Error('Incomplete OpenWiki claims for ' + path)
    }
  }
  return names
}

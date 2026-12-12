import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { validate } from './artifact.mjs'

const git = (...args) => execFileSync('git', args, { encoding: 'utf8' }).trim()
const [dir, sha] = process.argv.slice(2)
const files = validate(dir, sha)
if (git('rev-parse', 'HEAD') !== sha || git('diff', '--cached', '--name-only')) {
  throw Error('Expected a clean index at the source revision')
}

// Stage validated bytes as plain files. Never unpack into the checkout or
// follow an existing path in openwiki/. Other tracked files stay untouched.
const paths = files.map(name => 'openwiki/' + name)
for (const name of files) {
  const blob = execFileSync('git', ['hash-object', '-w', '--stdin'], {
    input: readFileSync(join(dir, name)), encoding: 'utf8',
  }).trim()
  git('update-index', '--add', '--cacheinfo', '100644', blob, 'openwiki/' + name)
}
const changes = git('diff', '--cached', '--no-renames', '--name-only')
if (changes && !changes.split('\n').every(path => paths.includes(path))) {
  throw Error('Changes outside the generated guide')
}

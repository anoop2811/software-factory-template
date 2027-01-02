// Exercise the actual page handlers without installing a browser in CI.
// A response may arrive even after its request was aborted. specs/007-policy-explorer.md:33
import assert from 'node:assert/strict'
import { setImmediate as tick } from 'node:timers/promises'

function element(value) {
  const children = new Map()
  return {
    value, selectedOptions:[{text:value}], dataset:{}, hidden:true,
    querySelector(key) {
      if (!children.has(key)) children.set(key, element())
      return children.get(key)
    },
    replaceChildren(child) { this.firstElementChild = child },
    cloneNode() { const copy = element(); copy.dataset = {...this.dataset}; return copy },
    replaceWith(child) { this.firstElementChild = child.firstElementChild },
    click() { this.onclick() }, focus() {}, select() {}, removeAttribute() {}
  }
}
const form = element()
const page = {harness:element('codex'), role:element('implementer'), action:element('edit'),
  path:element('PRIVATE_test.go'), result:{content:{firstElementChild:element()}}}
globalThis.document = {querySelector:() => form, getElementById:id => page[id] ??= element()}
globalThis.location = {origin:'http://127.0.0.1:8080'}
globalThis.window = {addEventListener() {}}
const requests = []
globalThis.fetch = (url, options) => new Promise(resolve => requests.push({url, options, resolve}))
await import('../../internal/uicmd/web/policy.js')
const first = requests.shift()
assert.equal(first.url, 'preview')
assert.equal(first.options.referrerPolicy, 'origin')
assert.equal(first.options.body.get('path'), 'PRIVATE_test.go')
const submit = () => form.onsubmit({preventDefault() {}})
const answer = prediction => ({ok:true, json:async () => ({observed:false, prediction})})
page.role.value = 'reviewer'
form.oninput()
assert(first.options.signal.aborted)
submit()
requests.shift().resolve(answer('no_denial'))
await tick()
assert.equal(page.latest.firstElementChild.dataset.prediction, 'no_denial')
page.keep.click()
assert.equal(page.baseline.firstElementChild.dataset.prediction, 'no_denial')
first.resolve(answer('would_deny'))
await tick()
assert.equal(page.latest.firstElementChild.dataset.prediction, 'no_denial')
// A second request with unchanged inputs still supersedes an older result.
submit()
const older = requests.shift()
submit()
requests.shift().resolve(answer('unknown'))
await tick()
older.resolve(answer('would_deny'))
await tick()
assert.equal(page.latest.firstElementChild.dataset.prediction, 'unknown')
page.keep.click()
assert.equal(page.baseline.firstElementChild.dataset.prediction, 'unknown')
page.path.value = 'other.go'
form.oninput()
assert.equal(page.latest.firstElementChild, undefined)
assert.equal(page.baseline.firstElementChild.dataset.prediction, 'unknown')
page.clear.click()
assert.equal(page.baseline.firstElementChild, undefined)
console.log('Policy explorer passed delayed response, edit and comparison checks')

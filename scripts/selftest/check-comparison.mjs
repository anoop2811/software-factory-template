// Exercise the private board's actual comparison and refresh rules.
// specs/008-verification-evidence.md:39
import assert from 'node:assert/strict'
import {observation, stillPresent, comparison, clue, checkGap, refreshSelection} from '../../internal/uicmd/web/checks.js'

const first = {head:'f'.repeat(40), source:'a'.repeat(64), outcome:'failed', diagnostic:'test_failure'}
const next = {...first, source:'a'.repeat(63)+'b', outcome:'completed', diagnostic:undefined}
const task = {id:'shipping/retry', loop:{started:'today', checks:[next, first]}}
assert.equal(observation({id:task.id}, 0), null)
assert.equal(observation(task, 2), null)
const earlier = observation(task, 1)
assert.match(clue(earlier.check), /assertion/)
assert.match(comparison(first, next), /Same commit.*different source/)
assert.match(comparison(first, first), /same source/)
assert.match(comparison(first, {...next, head:'b'.repeat(40)}), /Different commit/)
assert.match(comparison(first, {}), /unknown/i)
assert.match(comparison({}, {}), /unknown/i)
assert.equal(stillPresent(earlier, [{...task, runs:[{}]}]), true)
assert.equal(stillPresent(earlier, [{...task, id:'other/retry'}]), false)
assert.equal(stillPresent(earlier, []), false)
assert.equal(stillPresent(earlier, [{...task, loop:{...task.loop, checks:[next,next,first]}}]), false)
assert.equal(stillPresent(earlier, [{...task, loop:{...task.loop, started:'later'}}]), false)
const other = {...task, id:'other/retry'}
const shifted = {...other, loop:{...other.loop, checks:[first,next,first]}}
const selected = observation(other,0)
const cleared = {kept:null, inspected:null, notify:true}
assert.deepEqual(refreshSelection(earlier, selected, [task,other]), {kept:earlier, inspected:selected, notify:false})
for(const index of [0,1]) assert.deepEqual(refreshSelection(earlier, observation(other,index), [task,shifted]), cleared)
assert.deepEqual(refreshSelection(earlier, selected, [other]), cleared)
assert.deepEqual(refreshSelection(null, selected, []), {...cleared, notify:false})
const gaps = {id:task.id, loop:{checkPosition:5, checks:Array(5).fill({outcome:'unknown'})}}
const advanced = {...gaps, loop:{...gaps.loop, checkPosition:6}}
assert.deepEqual(refreshSelection(observation(gaps,0), null, [advanced]), cleared)
assert.match(clue({outcome:'failed',diagnostic:'constructor'}), /No cause/)
assert.equal(checkGap({outcome:'manual_failed'}), 'Check missing')
assert.equal(checkGap(), '')
assert.equal(checkGap({outcome:'manual_passed'}), 'Check missing')
assert.equal(checkGap({outcome:'approved',checks:[first]}), 'Conflicting results')
assert.equal(checkGap({outcome:'manual_failed',checks:[next]}), 'Conflicting results')
assert.equal(checkGap({outcome:'manual_failed',checks:[first]}), '')
assert.equal(checkGap({outcome:'manual_passed',checks:[{outcome:'unknown'},next]}), 'Check unknown')
console.log('Console check comparison passed identity, missing data and refresh checks')

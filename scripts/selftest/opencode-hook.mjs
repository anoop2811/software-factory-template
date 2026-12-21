// Exercise the real adapter without a client, installed SDK or model call.
// Run with node --experimental-strip-types scripts/selftest/opencode-hook.mjs.
// docs/DECISION_LOG.md:9870.
import assert from "node:assert/strict"
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { pathToFileURL } from "node:url"

const directory = mkdtempSync(join(tmpdir(), "factory opencode "))
try {
  const module = join(directory, "factory-hooks.mts")
  copyFileSync(new URL("../../.opencode/plugin/factory-hooks.ts", import.meta.url), module)
  const { default: factoryHooks } = await import(pathToFileURL(module).href)
  const hooks = await factoryHooks({ directory })
  for (const agent of ["implementer", "reviewer"]) {
    await hooks["chat.message"]({ sessionID: agent, agent })
  }
  const before = (tool, sessionID = "implementer") => hooks["tool.execute.before"](
    { tool, sessionID, callID: "test" },
    { args: { filePath: "example_test.go" } },
  )

  const bin = join(directory, "scripts", "hooks")
  mkdirSync(bin, { recursive: true })
  const script = join(bin, "test-edit-denial.sh")
  function install(result) {
    writeFileSync(script, `#!/bin/sh
set -eu
cat > "$0.input"
printf '%s' "$FACTORY_AGENT_ROLE" > "$0.role"
echo DENIED >&2
${result}
`, { mode: 0o700 })
  }

  // Only the shared script decides policy, even for a test-looking path.
  install("exit 2")
  for (const tool of ["edit", "write"]) {
    await assert.rejects(before(tool), /DENIED: implementer role/)
    assert.equal(readFileSync(script + ".role", "utf8"), "implementer")
    assert.deepEqual(JSON.parse(readFileSync(script + ".input", "utf8")), {
      tool_name: tool, tool_input: { file_path: "example_test.go" },
    })
  }
  // An explicit policy denial is authoritative for any role.
  await assert.rejects(before("write", "reviewer"), /DENIED:/)
  assert.equal(readFileSync(script + ".role", "utf8"), "")

  // Deliberately keep DENIED on stderr to prove exit 0 alone authorizes the edit.
  install("exit 0")
  await before("edit")
  await before("write")
  await before("edit", "reviewer")
  assert.equal(readFileSync(script + ".role", "utf8"), "")

  // A check can trap the timeout signal and exit successfully. Bound the
  // wait even if the adapter never sends a signal, then fail the assertion.
  const lateSuccess = `trap 'exit 0' TERM
i=0
while [ "$i" -lt 50 ]; do
  sleep 0.2
  i=$((i + 1))
done
exit 0`
  // The same stderr must not turn a failed check into a policy decision.
  for (const command of ["exit 1", "kill -TERM $$", lateSuccess]) {
    install(command)
    await assert.rejects(before("write"), /could not confirm/i, command)
  }
  rmSync(script)
  await assert.rejects(before("edit"), /could not confirm/i, "missing shared script")
  await before("write", "reviewer")

  const filePath = resolve(directory, "example.go")
  writeFileSync(filePath, "package example\nfunc f(){}")
  await hooks["tool.execute.after"](
    { tool: "edit", sessionID: "implementer", callID: "test", args: { filePath } },
    { title: "edit", output: "", metadata: {} },
  )
  assert.equal(readFileSync(filePath, "utf8"), "package example\n\nfunc f() {}\n")

  const memory = join(directory, "memory")
  mkdirSync(memory)
  await hooks.event({ event: { type: "session.idle", properties: { sessionID: "reviewer" } } })
  assert.match(readFileSync(join(memory, ".pending-lesson-reminder"), "utf8"), /^sessionID: reviewer\n/)
  console.log("OpenCode hook: policy, role separation, inconclusive checks, gofmt and idle reminder passed")
} finally {
  rmSync(directory, { recursive: true, force: true })
}

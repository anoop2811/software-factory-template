# Does an approved excerpt change the outcome of a refund task?

The ticket asks an implementer to classify refunds. A customer policy in the
checkout settles what happens at the threshold. Both runs see the same files
and receive the same ticket. Only the second run receives the reviewed policy
excerpt in its prompt. A shell oracle exercises the submitted implementation
at the boundary and on either side.

## Reproduce the comparison

From the factory source checkout, run the focused acceptance test. It uses a
scripted Claude Code stand-in and requires no account or model calls.

```sh
report_dir=$(mktemp -d)
go test -count=1 -v ./acceptance \
  -ginkgo.focus='Offline paired context evaluation' -ginkgo.fail-on-empty \
  -ginkgo.json-report="$report_dir/suite.json"
```

To extract the paired result from the Ginkgo report with `jq`, run

```sh
jq -e '[.[].SpecReports[] | select(.State == "passed")
  | .ReportEntries[]? | select(.Name == "context-pair")
  | .Value.AsJSON | fromjson] | select(length == 1) | first' \
  "$report_dir/suite.json" > "$report_dir/pair.json" &&
  cat "$report_dir/pair.json"
```

The test stages a single task in disposable copies of the golden scorer's
directory structure. In each measured run, the custom runner invokes
`factory budget run` in a fresh Git worktree. A third run with budgets
disabled checks that the factory refuses admission before launching the
client. It contributes no oracle attempt to either arm. The project's
ordinary golden-task baselines stay separate.

The scorer passes the absolute path to `budget-runner.sh`. Keep the scripted
`claude` beside it. Each measured attempt reserves a new receipt directory.
The test also retries a used path and checks that the runner refuses it before
changing the worktree or the original receipts.

Keep `pair.json` with the source revision you ran. For two reports produced by
the command above, this check succeeds when both have the same comparison ID.
A different task tree, request, approved payload, runner, client, factory
binary, model, role or limits requires a fresh comparison. Different builds
or platforms can produce different factory binaries and IDs.

```sh
jq -se 'length == 2 and (.[0].comparison_id | type == "string")
  and (.[0].comparison_id == .[1].comparison_id)' first/pair.json second/pair.json
```

## What the offline run measured

| Input to the scripted client | Refunds of $99 / $100 / $101 | Oracle passes / attempts |
|---|---|---|
| Ordinary ticket | automatic / manual / manual | 0/1 |
| Same ticket with the approved policy | automatic / automatic / manual | 1/1 |

The stand-in uses the plausible but wrong “100 or more” interpretation unless
its input contains the policy's “over 100” rule. That one-word distinction
changes the outcome at exactly $100. The selected policy is 70 UTF-8 bytes;
its serialized context payload, including the citation, is 265 bytes.
The difference is one passing attempt. The usage counters and client cost
estimate come from the stand-in. Provider billing is unknown.
**Live comparison unmeasured.**

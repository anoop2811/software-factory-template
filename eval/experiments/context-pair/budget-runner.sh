#!/bin/sh
# Custom runner for the offline paired golden-task evaluation.
set -eu

: "${PAIR_FACTORY:?expected an absolute path to the built factory}"
: "${PAIR_EVIDENCE:?expected a private, empty evidence directory}"
: "${FACTORY_CONFIG:?expected the experiment budget configuration}"
fixture_dir=$(CDPATH='' cd -P -- "${0%/*}" && pwd -P)
resolved=$(command -v claude) || resolved=''
if ! [ "$resolved" -ef "$fixture_dir/claude" ]; then
  printf '%s\n' 'Refusing to run without the sibling offline Claude fixture first on PATH.' >&2
  exit 2
fi

cd -- "${1:?expected the golden work directory}"
[ -f task.md ] && [ ! -e .git ] || exit 2
git init --quiet
git add --force -- .
git write-tree > "$PAIR_EVIDENCE/tree"
pwd -P > "$PAIR_EVIDENCE/worktree"

set -- budget run --harness claude --session pair --task refund --role implementer --prompt-file task.md --json
if [ -n "${PAIR_CONTEXT_DIGEST:-}" ]; then
  set -- "$@" --context-request request.json --expect-context "$PAIR_CONTEXT_DIGEST"
fi
status=0
"$PAIR_FACTORY" "$@" > "$PAIR_EVIDENCE/budget.jsonl" || status=$?
printf '%s\n' "$status" > "$PAIR_EVIDENCE/status"
exit "$status"

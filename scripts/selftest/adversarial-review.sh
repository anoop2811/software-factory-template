#!/bin/bash
set -euo pipefail

# Historical transport evidence, fake HTTP only. Current source routing is
# covered independently in Go. docs/adr/0135-go-source-review-entrypoints.md:46.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
command -v jq >/dev/null 2>&1 || { echo "adversarial-review selftest: jq is required" >&2; exit 1; }
FIXTURE="$(mktemp -d "${TMPDIR:-/tmp}/factory-adversarial-review.XXXXXX")"
trap 'rm -rf "$FIXTURE"' EXIT
mkdir -p "$FIXTURE/template/scripts/lib" "$FIXTURE/bin"
for source in scripts/adversarial-review.sh scripts/lib/config.sh; do
  git -C "$ROOT" show "f3a0b6520917e104883cc89b123d7244fa0c46a7:$source" > "$FIXTURE/template/$source"
done

# Current repository settings use current readers with an isolated native owner.
# The filtered observer environment must not compile the operator's checkout.
# docs/adr/0136-go-source-configuration-entrypoints.md:72.
CURRENT_READER="$ROOT/scripts/lib/config.sh"
if [ "$(sed -n '2p' "$CURRENT_READER")" = '# Factory native configuration reader: source-v1' ]; then
  mkdir -p "$FIXTURE/current/scripts/lib" "$FIXTURE/current/runtime/shell"
  cp "$CURRENT_READER" "$FIXTURE/current/scripts/lib/config.sh"
  for bridge in readers.sh config.sh source.sh; do
    cp "$ROOT/runtime/shell/$bridge" "$FIXTURE/current/runtime/shell/$bridge"
  done
  ( cd "$ROOT" && /usr/bin/env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off \
    go build -mod=readonly -o "$FIXTURE/current/factory" ./cmd/factory )
  CURRENT_READER="$FIXTURE/current/scripts/lib/config.sh"
fi

cat > "$FIXTURE/bin/curl" <<'CURL'
#!/bin/bash
set -euo pipefail
printf 'x' >> "$FIXTURE_CALLS"
printf '%s\n' "$@" > "$FIXTURE_ARGS"
output=""; format=""; limit=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    -d) printf '%s' "$2" > "$FIXTURE_BODY"; shift 2 ;;
    --data-binary)
      case "$2" in
        @*) cat -- "${2#@}" > "$FIXTURE_BODY" ;;
        *) printf '%s' "$2" > "$FIXTURE_BODY" ;;
      esac
      shift 2 ;;
    -o|--output) output="$2"; shift 2 ;;
    -w|--write-out) format="$2"; shift 2 ;;
    --max-time) limit="$2"; shift 2 ;;
    *) shift ;;
  esac
done
status="${FIXTURE_CURL_STATUS:-0}"
if [ "${FIXTURE_REQUIRED_SECONDS:-0}" -gt "$limit" ]; then status=28; fi
if [ -n "$output" ]; then
  cat "$FIXTURE_RESPONSE" > "$output"
  printf '%s\n' "$output" > "$FIXTURE_OUTPUT_RECORD"
  ls -ld "$output" | cut -c 2-10 > "$FIXTURE_MODE_RECORD"
else
  cat "$FIXTURE_RESPONSE"
fi
if [ -n "$format" ]; then
  format="${format//'%{http_code}'/${FIXTURE_HTTP_STATUS:-200}}"
  format="${format//'%{response_code}'/${FIXTURE_HTTP_STATUS:-200}}"
  format="${format//'%{time_total}'/${FIXTURE_TIME_TOTAL:-240.000}}"
  format="${format//'%{time_starttransfer}'/0.250}"
  format="${format//'%{size_download}'/660}"
  printf '%b' "$format"
fi
if [ "$status" -ne 0 ]; then printf '%s\n' 'private-curl-error fixture-not-a-secret' >&2; fi
exit "$status"
CURL
chmod +x "$FIXTURE/bin/curl"

cat > "$FIXTURE/bin/factory-go-client" <<'GOCLIENT'
#!/bin/bash
set -euo pipefail
printf 'x' >> "$FIXTURE_GO_CALLS"
printf '%s\n' "$@" > "$FIXTURE_GO_ARGS"
cat > "$FIXTURE_GO_BODY"
printf '%s\n%s\n%s\n' "${REVIEW_API_KEY-}" "${REVIEW_TIMEOUT_SECONDS-}" "${REVIEW_HTTP_RETRIES-}" > "$FIXTURE_GO_ENV"
if [ "${FIXTURE_GO_STATUS:-0}" -ne 0 ]; then
  printf '%s\n' 'fixture Go client failed; private payload must not trigger curl fallback' >&2
  exit "$FIXTURE_GO_STATUS"
fi
cat "$FIXTURE_GO_RESPONSE"
GOCLIENT
chmod +x "$FIXTURE/bin/factory-go-client"

PASSED=0
FAILED=0
STATUS=0

reset_fixture() {
  STATUS="not run"
  rm -f "$FIXTURE/factory.config"
  cat > "$FIXTURE/factory.yaml" <<'CONFIG'
model_provider: openrouter
review_model: z-ai/glm-5.3-flash
CONFIG
  printf '%s\n' '+a real diff' > "$FIXTURE/diff.patch"
  printf '%s' '{"choices":[{"finish_reason":"stop","message":{"content":"### major — example.go:1\nA concrete finding."}}]}' > "$FIXTURE/response.json"
  : > "$FIXTURE/calls"
  : > "$FIXTURE/args"
  : > "$FIXTURE/body.json"
  : > "$FIXTURE/output-path"
  : > "$FIXTURE/output-mode"
  : > "$FIXTURE/go-calls"
  : > "$FIXTURE/go-args"
  : > "$FIXTURE/go-body.json"
  : > "$FIXTURE/go-env"
  printf '%s\n' '### major — streamed.go:1' 'A complete streamed finding.' > "$FIXTURE/go-response"
  mkdir -p "$FIXTURE/http-temp"
  chmod 700 "$FIXTURE/http-temp"
  printf '%s' 'preserve sibling' > "$FIXTURE/http-temp/sentinel"
}

run_review() {
  STATUS=0
  env -i PATH="$FIXTURE/bin:$PATH" \
    FACTORY_CONFIG="$FIXTURE/factory.yaml" REVIEW_API_KEY=fixture-not-a-secret \
    FIXTURE_CALLS="$FIXTURE/calls" FIXTURE_ARGS="$FIXTURE/args" \
    FIXTURE_BODY="$FIXTURE/body.json" FIXTURE_RESPONSE="$FIXTURE/response.json" \
    FIXTURE_OUTPUT_RECORD="$FIXTURE/output-path" FIXTURE_MODE_RECORD="$FIXTURE/output-mode" \
    FIXTURE_GO_CALLS="$FIXTURE/go-calls" FIXTURE_GO_ARGS="$FIXTURE/go-args" \
    FIXTURE_GO_BODY="$FIXTURE/go-body.json" FIXTURE_GO_ENV="$FIXTURE/go-env" \
    FIXTURE_GO_RESPONSE="$FIXTURE/go-response" \
    TMPDIR="$FIXTURE/http-temp" \
    "$@" bash "$FIXTURE/template/scripts/adversarial-review.sh" "$FIXTURE/diff.patch" \
    > "$FIXTURE/stdout" 2> "$FIXTURE/stderr" || STATUS=$?
}

one_request() { [ "$(wc -c < "$FIXTURE/calls")" -eq 1 ]; }
no_requests() { [ ! -s "$FIXTURE/calls" ]; }
one_go_request() { [ "$(wc -c < "$FIXTURE/go-calls")" -eq 1 ]; }
no_go_requests() { [ ! -s "$FIXTURE/go-calls" ]; }
failed_without_findings() { [ "$STATUS" -ne 0 ] && [ ! -s "$FIXTURE/stdout" ]; }

selected_go_client_contract() {
  run_review REVIEW_GO_CLIENT="$FIXTURE/bin/factory-go-client" REVIEW_HTTP_RETRIES=1 REVIEW_TIMEOUT_SECONDS=240
  [ "$STATUS" -eq 0 ] && no_requests && one_go_request || return 1
  [ "$(cat "$FIXTURE/go-args")" = $'review\nopenrouter' ] || return 1
  jq -e '.model == "z-ai/glm-5.3-flash" and .max_tokens == 8192 and (has("stream") | not) and (.messages | length) == 2' "$FIXTURE/go-body.json" >/dev/null || return 1
  [ "$(sed -n '1p' "$FIXTURE/go-env")" = fixture-not-a-secret ] || return 1
  [ "$(sed -n '2p' "$FIXTURE/go-env")" = 240 ] || return 1
  [ "$(sed -n '3p' "$FIXTURE/go-env")" = 1 ] || return 1
  cmp -s "$FIXTURE/go-response" "$FIXTURE/stdout"
}

selected_go_client_failure_has_no_fallback() {
  run_review REVIEW_GO_CLIENT="$FIXTURE/bin/factory-go-client" FIXTURE_GO_STATUS=73
  failed_without_findings && no_requests && one_go_request || return 1
  grep -q 'Go client failed' "$FIXTURE/stderr"
}

invalid_go_client_paths_refuse_without_execution() {
  local value literal
  mkdir -p "$FIXTURE/not-a-client"
  printf '%s' 'not executable' > "$FIXTURE/not-executable"
  printf -v literal '%s/$(touch "%s")' "$FIXTURE" "$FIXTURE/go-client-marker"
  for value in relative-client "$FIXTURE/absent-client" "$FIXTURE/not-a-client" "$FIXTURE/not-executable" "$literal"; do
    : > "$FIXTURE/calls"
    : > "$FIXTURE/go-calls"
    run_review "REVIEW_GO_CLIENT=$value"
    failed_without_findings && no_requests && no_go_requests || return 1
    [ ! -e "$FIXTURE/go-client-marker" ] || return 1
    grep -q 'REVIEW_GO_CLIENT' "$FIXTURE/stderr" || return 1
  done
}

selected_go_client_is_openrouter_only() {
  printf '%s' '{"content":[{"text":"No findings."}]}' > "$FIXTURE/response.json"
  run_review MODEL_PROVIDER=anthropic REVIEW_MODEL=fixture-anthropic REVIEW_GO_CLIENT="$FIXTURE/bin/factory-go-client"
  [ "$STATUS" -eq 0 ] && one_request && no_go_requests || return 1
  reset_fixture
  run_review MODEL_PROVIDER=openai REVIEW_MODEL=fixture-openai REVIEW_GO_CLIENT="$FIXTURE/bin/factory-go-client"
  [ "$STATUS" -eq 0 ] && one_request && no_go_requests
}

empty_go_client_keeps_legacy_openrouter() {
  run_review REVIEW_GO_CLIENT=
  [ "$STATUS" -eq 0 ] && one_request && no_go_requests
}

configured_success() {
  run_review
  [ "$STATUS" -eq 0 ] && [ ! -s "$FIXTURE/stderr" ] || return 1
  one_request || return 1
  grep -qFx 'https://openrouter.ai/api/v1/chat/completions' "$FIXTURE/args" || return 1
  jq -e '.model == "z-ai/glm-5.3-flash" and .messages[0].role == "system" and .messages[1].role == "user"' "$FIXTURE/body.json" >/dev/null || return 1
  printf '### major — example.go:1\nA concrete finding.\n' > "$FIXTURE/expected"
  cmp -s "$FIXTURE/expected" "$FIXTURE/stdout"
}

repository_default_provider() {
  local lane_settings
  cp "$ROOT/factory.yaml" "$FIXTURE/factory.yaml"
  ! grep -q '^model_provider:' "$FIXTURE/factory.yaml" || return 1
  lane_settings="$(env -i PATH="$PATH" FACTORY_CONFIG="$FIXTURE/factory.yaml" \
    bash -c '. "$1"; factory_config_get review_lane; printf "\n"; factory_config_get review_api_key_secret; printf "\n"; factory_config_get review_reasoning_effort; printf "\n"; factory_config_get review_openrouter_provider; printf "\n"; factory_config_get review_max_tokens' \
    config-reader "$CURRENT_READER")" || return 1
  [ "$lane_settings" = $'on\nOPENROUTER_API_KEY\nlow\ndeepinfra\n32768' ] || return 1
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  grep -qFx 'https://openrouter.ai/api/v1/chat/completions' "$FIXTURE/args" || return 1
  jq -e '.model == "z-ai/glm-5.3-flash" and .max_tokens == 32768 and .reasoning == {effort:"low"} and .provider == {order:["deepinfra"],allow_fallbacks:false,require_parameters:true} and .messages[1].role == "user"' "$FIXTURE/body.json" >/dev/null
}

# These source constraints do not prove GitHub runtime execution.
# Read the explicit scaffold layout fail-closed; identity/cache data may name the
# PR head, but executable code stays on the trusted base.
# docs/adr/0100-batched-review.md:83.
trusted_workflow_guard() {
  local workflow="$1" guard checkout runs head_uses unsafe_head_uses allowed_head_uses
  local lane="$2" expected_guard expected_ref resolver
  # Require each lane's own contract even when testing a temporary mutation.
  # docs/DECISION_LOG.md:9892.
  case "$lane" in
    repository)
      resolver="$(sed -n '/^  resolve:$/,/^    runs-on:/s/^    if: //p' "$workflow")"
      [ "$resolver" = "github.ref == format('refs/heads/{0}', github.event.repository.default_branch) && (github.event_name == 'workflow_dispatch' || (github.event_name == 'workflow_run' && github.event.workflow_run.event == 'pull_request' && github.event.workflow_run.path == '.github/workflows/ci.yml' && github.event.workflow_run.head_repository.full_name == github.repository && github.event.workflow_run.run_attempt == 1 && github.run_attempt == 1))" ] || return 1
      # The trusted checkout and the PR comparison base can differ. docs/DECISION_LOG.md:9925.
      sed -n '/^  resolve:$/,/^  review:$/p' "$workflow" | grep -F '.base.ref == env.DEFAULT_BRANCH and ' >/dev/null || return 1
      expected_guard="needs.resolve.outputs.pr != '' && needs.resolve.outputs.base != '' && needs.resolve.outputs.sha != '' && github.ref == format('refs/heads/{0}', github.event.repository.default_branch)"
      expected_ref='          ref: ${{ github.sha }}'
      ;;
    adopter)
      expected_guard="(github.event_name == 'pull_request_target' && github.event.pull_request.head.repo.full_name == github.repository && github.event.pull_request.base.ref == github.event.repository.default_branch) || (github.event_name == 'workflow_dispatch' && github.ref == format('refs/heads/{0}', github.event.repository.default_branch))"
      expected_ref='          ref: ${{ github.event.pull_request.base.sha || github.sha }}'
      ;;
    *) return 1 ;;
  esac
  guard="$(sed -n '/^  review:$/,/^    runs-on:/s/^    if: //p' "$workflow")"
  if [ "$guard" != "$expected_guard" ]; then
    printf 'unexpected privileged-job guard: %s\n' "$workflow" >&2
    return 1
  fi
  checkout="$(awk '
    function finish() {
      if (owns_checkout) saved = block
      block = ""; owns_checkout = 0
    }
    /^      - / { finish(); in_step = 1 }
    in_step && NF && $0 !~ /^      / { finish(); in_step = 0 }
    /^[[:space:]]*(-[[:space:]]*)?uses:[[:space:]]*actions\/checkout@/ {
      count++
      if (in_step) owns_checkout = 1
    }
    in_step { block = block $0 "\n" }
    END {
      finish()
      if (count != 1 || saved == "") exit 1
      printf "%s", saved
    }
  ' "$workflow")" || {
    printf 'expected exactly one explicit checkout step: %s\n' "$workflow" >&2
    return 1
  }
  if ! printf '%s\n' "$checkout" | grep -qE '^      (  uses:|- uses:) actions/checkout@[[:xdigit:]]{40}( #.*)?$' ||
     [ "$(printf '%s\n' "$checkout" | grep '^          ref:')" != "$expected_ref" ] ||
     [ "$(printf '%s\n' "$checkout" | grep '^          persist-credentials:')" != '          persist-credentials: false' ] ||
     grep -qE 'github\.event\.pull_request\.head\.ref|github\.head_ref' "$workflow"; then
    printf 'unexpected trusted checkout configuration: %s\n' "$workflow" >&2
    return 1
  fi

  # Permit head identity only in admission, environment bindings and inert
  # cache keys. It must never enter run code as an Actions expression.
  head_uses="$(grep -E 'github\.event\.(pull_request\.head\.sha|workflow_run\.head_(sha|branch))|needs\.resolve\.outputs\.sha' "$workflow" || true)"
  if [ "$lane" = repository ]; then
    unsafe_head_uses="$(printf '%s\n' "$head_uses" | grep -vxF "    if: $expected_guard" |
      grep -vxF '      group: adversarial-review-${{ needs.resolve.outputs.pr }}-${{ needs.resolve.outputs.base }}-${{ needs.resolve.outputs.sha }}' |
      grep -vE '^          SOURCE_BRANCH: \$\{\{ github\.event\.workflow_run\.head_branch \}\}$|^          SOURCE_SHA: \$\{\{ github\.event\.workflow_run\.head_sha \}\}$|^      EXPECTED_HEAD: \$\{\{ needs\.resolve\.outputs\.sha \}\}$|^          key: factory-review-v1-.*\$\{\{ needs\.resolve\.outputs\.sha \}\}.*$' || true)"
  else
    unsafe_head_uses="$(printf '%s\n' "$head_uses" | grep -vE '^      EXPECTED_HEAD: \$\{\{ github\.event\.pull_request\.head\.sha \}\}$|^          key: factory-review-v1-.*\$\{\{ github\.event\.pull_request\.head\.sha \|\| github\.sha \}\}.*$' || true)"
  fi
  [ -z "$unsafe_head_uses" ] || {
    printf 'head identity appears outside inert bindings: %s\n' "$workflow" >&2
    return 1
  }
  runs="$(awk '
    /^        run: / { active = 1; print; next }
    active && NF && $0 !~ /^          / { active = 0 }
    active { print }
  ' "$workflow")"
  # Exact inert uses only, including literal jq programs that mention $head.
  IFS= read -r -d '' allowed_head_uses <<'IDENTITY_ARGUMENTS' || :
          if [ -n "$EXPECTED_HEAD" ]; then args+=(--expected-head "$EXPECTED_HEAD"); fi
          jq -e --arg repo "$REPO" --arg branch "$DEFAULT_BRANCH" --arg base "$EXPECTED_BASE" --arg head "$EXPECTED_HEAD" \
            '.head.repo.full_name == $repo and .base.repo.full_name == $repo and .base.ref == $branch and ($base == "" or .base.sha == $base) and ($head == "" or .head.sha == $head)' \
          jq -e --arg repo "$REPO" --arg branch "$DEFAULT_BRANCH" --arg base "$EXPECTED_BASE" --arg head "$head" \
            '.head.repo.full_name == $repo and .base.repo.full_name == $repo and .base.ref == $branch and .base.sha == $base and .head.sha == $head' \
          jq -n --arg status "$status" --arg repository "$REPO" --arg base "$EXPECTED_BASE" --arg head "$head" \
            '{version:1,mode:"legacy-single-request",status:$status,repository:$repository,base:$base,head:$head,batch_coverage_available:false}' \
            printf 'Commit: `%s`. Compatibility single request; no batch coverage manifest.\n\n' "$head"
IDENTITY_ARGUMENTS
  unsafe_head_uses="$(printf '%s\n' "$runs" |
    grep -E 'EXPECTED_HEAD|\$\{?head([^[:alnum:]_]|$)' |
    grep -vxF -f <(printf '%s\n' "$allowed_head_uses") || true)"
  [ -z "$unsafe_head_uses" ] || {
    printf 'head identity used outside literal identity arguments: %s\n' "$workflow" >&2
    return 1
  }
}

trusted_base_guard() {
  local workflow mutation lane
  for workflow in "$ROOT/packs/review-lane/review-pr.yml" "$ROOT/.github/workflows/adversarial-review.yml"; do
    lane=adopter
    if [ "$workflow" = "$ROOT/.github/workflows/adversarial-review.yml" ]; then lane=repository; fi
    trusted_workflow_guard "$workflow" "$lane" || return 1

    # Negative controls retain the old untrusted-checkout/missing-guard checks
    # and cover the newly permitted manual-dispatch and data-only head paths.
    for mutation in missing-guard untrusted-checkout missing-default-target missing-pr-base-ref unguarded-dispatch persisted-credentials execute-head-expression execute-head-variable checkout-derived-head execute-source-branch; do
      case "$mutation" in
        missing-guard) sed '/^    if: /d' "$workflow" ;;
        untrusted-checkout) sed 's/^          ref: .*/          ref: ${{ github.event.pull_request.head.sha }}/' "$workflow" ;;
        missing-default-target) sed -e 's/ \&\& github.event.pull_request.base.ref == github.event.repository.default_branch//' \
          -e "s|^    if: github.ref == format('refs/heads/{0}', github.event.repository.default_branch) \&\& |    if: |" "$workflow" ;;
        missing-pr-base-ref)
          [ "$lane" = repository ] || continue
          sed 's/\.base\.ref == env\.DEFAULT_BRANCH and //' "$workflow" ;;
        unguarded-dispatch) sed "s/ \&\& github.ref == format('refs\/heads\/{0}', github.event.repository.default_branch)//" "$workflow" ;;
        persisted-credentials) sed 's/persist-credentials: false/persist-credentials: true/' "$workflow" ;;
        execute-head-expression) sed '/^        run: |$/a\
          git checkout ${{ github.event.pull_request.head.sha }}
' "$workflow" ;;
        execute-head-variable) sed '/^        run: |$/a\
          git checkout "$EXPECTED_HEAD"
' "$workflow" ;;
        checkout-derived-head) sed '/^        run: |$/a\
          git checkout "$head"
' "$workflow" ;;
        execute-source-branch)
          [ "$lane" = repository ] || continue
          sed '/^        run: |$/a\
          git checkout ${{ github.event.workflow_run.head_branch }}
' "$workflow" ;;
      esac > "$FIXTURE/unsafe-workflow.yml"
      if cmp -s "$workflow" "$FIXTURE/unsafe-workflow.yml" ||
         trusted_workflow_guard "$FIXTURE/unsafe-workflow.yml" "$lane" >/dev/null 2>&1; then
        printf 'trusted guard accepted negative control %s: %s\n' "$mutation" "$workflow" >&2
        return 1
      fi
    done
  done
}

openrouter_cap() {
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

configured_max_tokens() {
  printf 'review_max_tokens: 12288\n' >> "$FIXTURE/factory.yaml"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.max_tokens == 12288' "$FIXTURE/body.json" >/dev/null
}

max_tokens_environment_override() {
  printf 'review_max_tokens: 12288\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_MAX_TOKENS=16384
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.max_tokens == 16384' "$FIXTURE/body.json" >/dev/null
}

empty_max_tokens_uses_default() {
  printf 'review_max_tokens: 12288\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_MAX_TOKENS=
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

invalid_max_tokens() {
  local value
  for value in 0 1023 32769 12.5 bad 999999999999999999999; do
    reset_fixture
    run_review "REVIEW_MAX_TOKENS=$value"
    failed_without_findings && no_requests || return 1
    grep -qi 'max_tokens' "$FIXTURE/stderr" || return 1
  done
}

truncation_refusal() {
  printf '%s' '{"choices":[{"finish_reason":"length","message":{"content":"### major — unfinished finding"}}]}' > "$FIXTURE/response.json"
  run_review
  failed_without_findings && one_request || return 1
  grep -qi 'incomplete' "$FIXTURE/stderr"
}

literal_diff() {
  printf '+literal $(touch "%s") and `touch "%s"` and "quoted" \\slashes\n' "$FIXTURE/dollar-marker" "$FIXTURE/backtick-marker" > "$FIXTURE/diff.patch"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  [ ! -e "$FIXTURE/dollar-marker" ] && [ ! -e "$FIXTURE/backtick-marker" ] || return 1
  jq -e --rawfile diff "$FIXTURE/diff.patch" '.messages[1].content | contains($diff | rtrimstr("\n"))' "$FIXTURE/body.json" >/dev/null
}

missing_key() {
  run_review REVIEW_API_KEY=
  failed_without_findings && no_requests || return 1
  grep -q 'no REVIEW_API_KEY' "$FIXTURE/stderr"
}

http_failure() {
  run_review FIXTURE_CURL_STATUS=28
  failed_without_findings && one_request || return 1
  grep -qFx -- '--max-time' "$FIXTURE/args" && grep -qFx '1200' "$FIXTURE/args" || return 1
  ! grep -qE '^--retry([=-]|$)' "$FIXTURE/args"
}

provider_error() {
  printf '%s' '{"error":{"message":"fixture provider refusal"}}' > "$FIXTURE/response.json"
  run_review
  failed_without_findings && one_request || return 1
  grep -q 'fixture provider refusal' "$FIXTURE/stderr"
}

empty_diff() {
  printf ' \n\t\n' > "$FIXTURE/diff.patch"
  run_review
  [ "$STATUS" -eq 0 ] && no_requests || return 1
  grep -q 'No reviewable change' "$FIXTURE/stdout"
}

anthropic_contract() {
  printf '%s' '{"content":[{"text":"No findings."}]}' > "$FIXTURE/response.json"
  run_review MODEL_PROVIDER=anthropic REVIEW_MODEL=fixture-anthropic REVIEW_REASONING_EFFORT=unsupported-fixture-value REVIEW_OPENROUTER_PROVIDER=invalid,route
  [ "$STATUS" -eq 0 ] && one_request || return 1
  grep -qFx 'https://api.anthropic.com/v1/messages' "$FIXTURE/args" || return 1
  jq -e '.model == "fixture-anthropic" and .max_tokens == 4096 and (has("reasoning") | not) and (has("provider") | not) and (.system | type == "string") and .messages[0].role == "user"' "$FIXTURE/body.json" >/dev/null || return 1
  grep -qFx 'No findings.' "$FIXTURE/stdout"
}

openai_contract() {
  run_review MODEL_PROVIDER=openai REVIEW_MODEL=fixture-openai REVIEW_REASONING_EFFORT=unsupported-fixture-value REVIEW_OPENROUTER_PROVIDER=invalid,route
  [ "$STATUS" -eq 0 ] && one_request || return 1
  grep -qFx 'https://api.openai.com/v1/chat/completions' "$FIXTURE/args" || return 1
  jq -e '.model == "fixture-openai" and (keys | sort) == ["messages","model"] and (.messages | length) == 2' "$FIXTURE/body.json" >/dev/null
}

openai_response_unchanged() {
  printf '%s' '{"choices":[{"finish_reason":"length","message":{"content":"Legacy OpenAI partial response."}}]}' > "$FIXTURE/response.json"
  run_review MODEL_PROVIDER=openai REVIEW_MODEL=fixture-openai
  [ "$STATUS" -eq 0 ] && [ ! -s "$FIXTURE/stderr" ] && one_request || return 1
  grep -qFx 'Legacy OpenAI partial response.' "$FIXTURE/stdout"
}

environment_override() {
  run_review MODEL_PROVIDER=openrouter REVIEW_MODEL=fixture-explicit-model
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.model == "fixture-explicit-model"' "$FIXTURE/body.json" >/dev/null
}

malformed_response() {
  printf '%s' '{broken json' > "$FIXTURE/response.json"
  run_review
  failed_without_findings && one_request || return 1
  grep -q 'returned no review' "$FIXTURE/stderr"
}

missing_diff() {
  rm "$FIXTURE/diff.patch"
  run_review
  failed_without_findings && no_requests || return 1
  grep -q 'usage:' "$FIXTURE/stderr"
}

no_findings_success() {
  printf '%s' '{"choices":[{"finish_reason":"stop","message":{"content":"No findings."}}]}' > "$FIXTURE/response.json"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  grep -qFx 'No findings.' "$FIXTURE/stdout"
}

# Request configuration only: gateway vocabulary is not a claim that every
# model supports every effort. docs/adr/0054-explicit-review-reasoning-effort.md:20.
configured_reasoning() {
  printf 'review_reasoning_effort: low\n' >> "$FIXTURE/factory.yaml"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.reasoning == {effort:"low"} and .max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

unconfigured_reasoning() {
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '(has("reasoning") | not) and .max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

reasoning_environment_override() {
  printf 'review_reasoning_effort: low\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_REASONING_EFFORT=high
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.reasoning == {effort:"high"}' "$FIXTURE/body.json" >/dev/null
}

reasoning_empty_override() {
  printf 'review_reasoning_effort: high\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_REASONING_EFFORT=
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e 'has("reasoning") | not' "$FIXTURE/body.json" >/dev/null
}

legacy_reasoning_precedence() {
  printf 'REVIEW_REASONING_EFFORT=high\n' > "$FIXTURE/factory.config"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.reasoning == {effort:"high"}' "$FIXTURE/body.json" >/dev/null || return 1
  reset_fixture
  printf 'REVIEW_REASONING_EFFORT=high\n' > "$FIXTURE/factory.config"
  printf 'review_reasoning_effort: low\n' >> "$FIXTURE/factory.yaml"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.reasoning == {effort:"low"}' "$FIXTURE/body.json" >/dev/null
}

gateway_reasoning_values() {
  local effort
  for effort in none minimal low medium high xhigh max; do
    reset_fixture
    run_review "REVIEW_REASONING_EFFORT=$effort"
    [ "$STATUS" -eq 0 ] && one_request || return 1
    jq -e --arg effort "$effort" '.reasoning == {effort:$effort} and .max_tokens == 8192' "$FIXTURE/body.json" >/dev/null || return 1
  done
}

invalid_configured_reasoning() {
  printf 'review_reasoning_effort: unsupported-effort\n' >> "$FIXTURE/factory.yaml"
  run_review
  failed_without_findings && no_requests || return 1
  grep -qi 'reasoning' "$FIXTURE/stderr"
}

literal_invalid_reasoning() {
  local literal
  printf -v literal '$(touch "%s")' "$FIXTURE/reasoning-marker"
  run_review "REVIEW_REASONING_EFFORT=$literal"
  [ ! -e "$FIXTURE/reasoning-marker" ] || return 1
  failed_without_findings && no_requests || return 1
  grep -qi 'reasoning' "$FIXTURE/stderr"
}

configured_route() {
  printf 'review_openrouter_provider: deepinfra\n' >> "$FIXTURE/factory.yaml"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.provider == {order:["deepinfra"],allow_fallbacks:false,require_parameters:true} and .max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

unconfigured_route() {
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e 'has("provider") | not' "$FIXTURE/body.json" >/dev/null
}

route_environment_override() {
  printf 'review_openrouter_provider: deepinfra\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_OPENROUTER_PROVIDER=deepinfra/fp8
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.provider == {order:["deepinfra/fp8"],allow_fallbacks:false,require_parameters:true}' "$FIXTURE/body.json" >/dev/null
}

route_empty_override() {
  printf 'review_openrouter_provider: deepinfra\n' >> "$FIXTURE/factory.yaml"
  run_review REVIEW_OPENROUTER_PROVIDER=
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e 'has("provider") | not' "$FIXTURE/body.json" >/dev/null
}

legacy_route_precedence() {
  printf 'REVIEW_OPENROUTER_PROVIDER=deepinfra/fp8\n' > "$FIXTURE/factory.config"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.provider == {order:["deepinfra/fp8"],allow_fallbacks:false,require_parameters:true}' "$FIXTURE/body.json" >/dev/null || return 1
  reset_fixture
  printf 'REVIEW_OPENROUTER_PROVIDER=deepinfra/fp8\n' > "$FIXTURE/factory.config"
  printf 'review_openrouter_provider: deepinfra\n' >> "$FIXTURE/factory.yaml"
  run_review
  [ "$STATUS" -eq 0 ] && one_request || return 1
  jq -e '.provider == {order:["deepinfra"],allow_fallbacks:false,require_parameters:true}' "$FIXTURE/body.json" >/dev/null
}

# Slug grammar is a local input contract, not proof that a provider exists.
accepted_route_slugs() {
  local route
  for route in deepinfra deepinfra/fp8 provider-name/endpoint-2; do
    reset_fixture
    run_review "REVIEW_OPENROUTER_PROVIDER=$route"
    [ "$STATUS" -eq 0 ] && one_request || return 1
    jq -e --arg route "$route" '.provider == {order:[$route],allow_fallbacks:false,require_parameters:true}' "$FIXTURE/body.json" >/dev/null || return 1
  done
}

invalid_configured_routes() {
  local route
  for route in DeepInfra deepinfra/ deepinfra//fp8 /deepinfra deepinfra_fp8 deepinfra,other 'deepinfra other'; do
    reset_fixture
    printf 'review_openrouter_provider: %s\n' "$route" >> "$FIXTURE/factory.yaml"
    run_review
    failed_without_findings && no_requests || return 1
    grep -qi 'provider' "$FIXTURE/stderr" || return 1
  done
}

literal_invalid_route() {
  local literal
  printf -v literal '$(touch "%s")' "$FIXTURE/route-marker"
  run_review "REVIEW_OPENROUTER_PROVIDER=$literal"
  [ ! -e "$FIXTURE/route-marker" ] || return 1
  failed_without_findings && no_requests || return 1
  grep -qi 'provider' "$FIXTURE/stderr"
}

timeout_delayed_success() {
  run_review FIXTURE_REQUIRED_SECONDS=600
  [ "$STATUS" -eq 0 ] && one_request && [ ! -s "$FIXTURE/stderr" ] || return 1
  grep -q 'A concrete finding' "$FIXTURE/stdout" || return 1
  jq -e '.max_tokens == 8192' "$FIXTURE/body.json" >/dev/null
}

timeout_overrides() {
  local value
  for value in 1 240 480 1200 0001200 000240 ''; do
    : > "$FIXTURE/calls"
    run_review "REVIEW_TIMEOUT_SECONDS=$value"
    [ "$STATUS" -eq 0 ] && one_request || return 1
    case "$value" in ''|1200|0001200) value=1200 ;; 000240) value=240 ;; esac
    grep -qFx -- "$value" "$FIXTURE/args" || return 1
    grep -qFx -- '--connect-timeout' "$FIXTURE/args" || return 1
    grep -qFx -- '15' "$FIXTURE/args" || return 1
  done
}

timeout_invalid() {
  local value
  for value in 0 1201 -1 1.5 1e2 ' 240' abc 999999999999999999999999999999999999; do
    : > "$FIXTURE/calls"
    run_review "REVIEW_TIMEOUT_SECONDS=$value"
    failed_without_findings && no_requests || return 1
    grep -q 'REVIEW_TIMEOUT_SECONDS' "$FIXTURE/stderr" || return 1
  done
}

timeout_diagnostics() {
  run_review FIXTURE_CURL_STATUS=28
  failed_without_findings && one_request || return 1
  grep -qi 'timed out' "$FIXTURE/stderr" || return 1
  grep -q '28' "$FIXTURE/stderr" && grep -q '200' "$FIXTURE/stderr" || return 1
  grep -q '240.000' "$FIXTURE/stderr" && grep -q '0.250' "$FIXTURE/stderr" && grep -q '660' "$FIXTURE/stderr" || return 1
  ! grep -qE 'private-curl-error|fixture-not-a-secret|A concrete finding' "$FIXTURE/stderr"
}

transport_diagnostics() {
  run_review FIXTURE_CURL_STATUS=7
  failed_without_findings && one_request || return 1
  grep -qi 'transport' "$FIXTURE/stderr" && grep -q '7' "$FIXTURE/stderr" || return 1
  ! grep -qE 'private-curl-error|fixture-not-a-secret|A concrete finding' "$FIXTURE/stderr"
}

http_status_refusal() {
  run_review FIXTURE_HTTP_STATUS=503
  failed_without_findings && one_request || return 1
  grep -q '503' "$FIXTURE/stderr" || return 1
  ! grep -q 'A concrete finding' "$FIXTURE/stderr"
}

timeout_all_providers() {
  local provider
  for provider in openrouter openai anthropic; do
    : > "$FIXTURE/calls"
    run_review "MODEL_PROVIDER=$provider" REVIEW_TIMEOUT_SECONDS=240 FIXTURE_CURL_STATUS=28
    failed_without_findings && one_request || return 1
    grep -qFx '240' "$FIXTURE/args" || return 1
    grep -qi 'timed out' "$FIXTURE/stderr" || return 1
  done
}

timeout_metric_sanitization() {
  run_review FIXTURE_CURL_STATUS=28 FIXTURE_TIME_TOTAL=$'private-metric\nfixture-not-a-secret'
  failed_without_findings && one_request || return 1
  grep -qi 'timed out' "$FIXTURE/stderr" || return 1
  ! grep -qE 'private-metric|fixture-not-a-secret|private-curl-error' "$FIXTURE/stderr"
}

timeout_private_cleanup() {
  local status path
  for status in 0 28 7; do
    : > "$FIXTURE/calls"
    run_review "FIXTURE_CURL_STATUS=$status"
    one_request || return 1
    [ -s "$FIXTURE/output-path" ] || return 1
    path="$(cat "$FIXTURE/output-path")"
    case "$path" in "$FIXTURE/http-temp/"*) ;; *) return 1 ;; esac
    [ "$(cat "$FIXTURE/output-mode")" = 'rw-------' ] || return 1
    [ ! -e "$path" ] || return 1
    [ "$(cat "$FIXTURE/http-temp/sentinel")" = 'preserve sibling' ] || return 1
    [ "$(find "$FIXTURE/http-temp" -mindepth 1 | wc -l | tr -d ' ')" = 1 ] || return 1
  done
}

timeout_workflow_wiring() {
  local file expected
  for file in "$ROOT/.github/workflows/adversarial-review.yml" "$ROOT/packs/review-lane/review-pr.yml"; do
    sed -n '/^      - name: Review$/,/^      - name: Post the review$/p' "$file" |
      grep -q '^          REVIEW_TIMEOUT_SECONDS:.*vars.REVIEW_TIMEOUT_SECONDS' || return 1
    # Check the exact job budgets, excluding shorter step-level timeouts.
    # docs/DECISION_LOG.md:9906.
    expected='review: 20'
    if [ "$file" = "$ROOT/.github/workflows/adversarial-review.yml" ]; then
      expected=$'resolve: 1\nreview: 19'
    fi
    [ "$(awk '/^  [[:alnum:]_-]+:$/ { job = $1 } /^    timeout-minutes: / { print job, $2 }' "$file")" = "$expected" ] || return 1
  done
}

go_client_workflow_wiring() {
  local active="$ROOT/.github/workflows/adversarial-review.yml"
  local generated="$ROOT/packs/review-lane/review-pr.yml"
  local build_line review_line

  # The privileged active workflow builds only trusted base source before the
  # secret-bearing review step, and pins setup-go by immutable commit.
  grep -qE '^        uses: actions/setup-go@[[:xdigit:]]{40}( #.*)?$' "$active" || return 1
  grep -qFx "          go-version: '1.27.5'" "$active" || return 1
  build_line="$(grep -nE 'go build .*cmd/factory|go build .*\./cmd/factory' "$active" | head -1 | cut -d: -f1)"
  review_line="$(grep -n '^      - name: Review$' "$active" | cut -d: -f1)"
  [ -n "$build_line" ] && [ -n "$review_line" ] && [ "$build_line" -lt "$review_line" ] || return 1
  sed -n '/^      - name: Review$/,/^      - name: Post the review$/p' "$active" |
    grep -q '^          REVIEW_GO_CLIENT:' || return 1
  sed -n '/^      - name: Review$/,/^      - name: Post the review$/p' "$active" |
    grep -q '^          REVIEW_HTTP_RETRIES:.*1' || return 1

  # Source-only preparation and compiler-free adopter classification now have
  # independent real-entrypoint coverage. The old blanket absence-of-setup-go
  # predicate cannot distinguish them. docs/adr/0135-go-source-review-entrypoints.md:78.
  # Keep the generated explicit-client wiring assertions here.
  sed -n '/^      - name: Review$/,/^      - name: Post the review$/p' "$generated" |
    grep -q '^          REVIEW_GO_CLIENT:.*vars.REVIEW_GO_CLIENT' || return 1
  sed -n '/^      - name: Review$/,/^      - name: Post the review$/p' "$generated" |
    grep -q '^          REVIEW_HTTP_RETRIES:.*vars.REVIEW_HTTP_RETRIES'
}

check() {
  local name="$1" scenario="$2"
  reset_fixture
  if "$scenario"; then
    PASSED=$((PASSED + 1))
    printf '  ok: %s\n' "$name"
  else
    FAILED=$((FAILED + 1))
    printf '  FAIL: %s (script status %s)\n' "$name" "$STATUS" >&2
    cat "$FIXTURE/stderr" >&2
  fi
}

check 'delayed completion gets bounded time without a larger token cap' timeout_delayed_success
check 'timeout overrides normalize and retain a separate connect bound' timeout_overrides
check 'invalid timeouts refuse before HTTP' timeout_invalid
check 'timeout diagnostics preserve numeric evidence without leaking partial data' timeout_diagnostics
check 'transport failures are distinct from absent review content' transport_diagnostics
check 'HTTP errors cannot turn valid-looking partial content into findings' http_status_refusal
check 'all providers share the same bounded timeout contract' timeout_all_providers
check 'malformed transport metrics cannot leak raw diagnostic data' timeout_metric_sanitization
check 'private response storage is cleaned without touching existing siblings' timeout_private_cleanup
check 'active and generated workflows expose the Actions timeout variable' timeout_workflow_wiring
check 'selected OpenRouter Go client receives literal JSON and bounded environment' selected_go_client_contract
check 'selected Go client failure never falls back to curl' selected_go_client_failure_has_no_fallback
check 'invalid Go client paths refuse without execution or HTTP' invalid_go_client_paths_refuse_without_execution
check 'Go client selection leaves Anthropic and OpenAI on legacy HTTP' selected_go_client_is_openrouter_only
check 'explicit empty Go client keeps legacy OpenRouter HTTP' empty_go_client_keeps_legacy_openrouter
check 'trusted active workflow builds Go while generated adopters remain opt-in' go_client_workflow_wiring
check 'configured OpenRouter model and markdown'  configured_success
check 'repository config uses default OpenRouter without native provider selection' repository_default_provider
check 'structural: privileged job requires same repository AND default base branch' trusted_base_guard
check 'OpenRouter default 8192-token response cap' openrouter_cap
check 'OpenRouter YAML output cap is configurable' configured_max_tokens
check 'caller output cap overrides YAML' max_tokens_environment_override
check 'empty caller output cap uses the safe default' empty_max_tokens_uses_default
check 'invalid output caps refuse before HTTP' invalid_max_tokens
check 'OpenRouter truncated output is incomplete, not review evidence' truncation_refusal
check 'diff content reaches JSON literally without execution' literal_diff
check 'missing API key refuses before HTTP' missing_key
check 'HTTP failure makes one bounded request without retries' http_failure
check 'provider error refuses with diagnostic' provider_error
check 'empty diff performs no HTTP request' empty_diff
check 'Anthropic request retains existing 4096-token cap' anthropic_contract
check 'OpenAI request body remains unchanged' openai_contract
check 'OpenAI length response retains its existing behavior' openai_response_unchanged
check 'caller model overrides configured model' environment_override
check 'malformed response cannot become approval' malformed_response
check 'missing diff refuses before HTTP' missing_diff
check 'complete no-findings answer remains valid' no_findings_success
check 'configured reasoning effort reaches OpenRouter within existing cap' configured_reasoning
check 'unconfigured reasoning preserves provider defaults' unconfigured_reasoning
check 'caller reasoning effort overrides configuration' reasoning_environment_override
check 'explicit empty caller effort omits configured reasoning' reasoning_empty_override
check 'legacy reasoning fallback remains below YAML precedence' legacy_reasoning_precedence
check 'documented gateway reasoning vocabulary is forwarded literally' gateway_reasoning_values
check 'invalid configured reasoning refuses before HTTP' invalid_configured_reasoning
check 'invalid caller reasoning is inert data and refuses before HTTP' literal_invalid_reasoning
check 'configured OpenRouter provider excludes fallbacks and requires parameters' configured_route
check 'unconfigured OpenRouter routing preserves provider defaults' unconfigured_route
check 'caller OpenRouter endpoint overrides configured provider' route_environment_override
check 'explicit empty caller route omits provider restriction' route_empty_override
check 'legacy OpenRouter route fallback remains below YAML precedence' legacy_route_precedence
check 'base and endpoint route slugs are forwarded literally' accepted_route_slugs
check 'invalid configured provider slugs refuse before HTTP' invalid_configured_routes
check 'invalid caller route is inert data and refuses before HTTP' literal_invalid_route

printf 'adversarial-review: %s passed, %s failed\n' "$PASSED" "$FAILED"
[ "$FAILED" -eq 0 ]

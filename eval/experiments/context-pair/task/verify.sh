#!/bin/sh
set -eu

check_refund() {
  actual=$(sh ./refund.sh "$1") || return 1
  if [ -n "${PAIR_EVIDENCE:-}" ]; then
    printf '%s %s\n' "$1" "$actual" >> "$PAIR_EVIDENCE/oracle-cases"
  fi
  if [ "$actual" != "$2" ]; then
    printf 'Refund of %s dollars: expected %s, got %s\n' "$1" "$2" "$actual" >&2
    return 1
  fi
}

status=0
check_refund 99 automatic || status=1
check_refund 100 automatic || status=1
check_refund 101 manual || status=1
exit "$status"

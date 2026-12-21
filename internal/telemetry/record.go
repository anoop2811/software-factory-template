package telemetry

import (
	"context"
	"strconv"
	"time"
)

// Retention is shared by all writers. Invalid settings disable recording
// rather than silently choosing a longer retention window.
func Retention(value string) int {
	if value == "" {
		return 90
	}
	days, err := strconv.Atoi(value)
	if err != nil || days < 1 || days > 365 {
		return 0
	}
	return days
}

// Record runs after the controller releases its locks. Contention or an
// unavailable database must never override the operational command result.
// A subsequent sync reconciles any missed records still in the ledger.
func Record(parent context.Context, root string, environment map[string]string) {
	days := Retention(environment["FACTORY_HISTORY_DAYS"])
	if days == 0 {
		return
	}
	// The ledger may have committed an interrupted invocation. Give it
	// the same bounded opportunity to sync after the command is canceled.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 2*time.Second)
	defer cancel()
	_, _ = syncHistory(ctx, root, time.Now(), days, false)
}

package budget

import (
	"encoding/json"
	"time"
)

// Activity is the allowlist for one managed invocation. Do not expose the
// extensible ledger itself to a browser. specs/004-factory-console.md:44.
type Activity struct {
	ID           string       `json:"id"`
	Session      string       `json:"session"`
	Task         string       `json:"task"`
	Harness      string       `json:"harness"`
	Role         string       `json:"role"`
	Status       string       `json:"status"`
	Outcome      string       `json:"outcome"`
	Started      string       `json:"started"`
	Attempt      string       `json:"attempt"`
	Seconds      json.Number  `json:"seconds"`
	Estimate     *json.Number `json:"estimate"`
	InputTokens  string       `json:"inputTokens,omitempty"`
	OutputTokens string       `json:"outputTokens,omitempty"`
	Digest       string       `json:"digest,omitempty"`
	Bytes        json.Number  `json:"bytes,omitempty"`
	Delivery     string       `json:"delivery,omitempty"`
}

// Activity projects validated history in admission order, preserving unknown costs.
func (h History) Activity() []Activity {
	rows := h.rows()
	result := make([]Activity, 0, len(rows))
	for _, r := range rows {
		a := Activity{
			ID: r["id"].(string), Session: r["session"].(string), Task: r["task"].(string),
			Harness: r["harness"].(string), Role: r["role"].(string), Status: r["status"].(string),
			Outcome: r["outcome"].(string), Attempt: r["attempt"].(json.Number).String(),
			Seconds: r["elapsed_seconds"].(json.Number),
		}
		if start, err := time.Parse(time.RFC3339, r["started_at"].(string)); err == nil {
			a.Started = start.UTC().Format(time.RFC3339)
		}
		if cost, ok := r["estimated_usd"].(json.Number); ok {
			a.Estimate = &cost
		}
		// Only project standard counters, preserving zero and exact integers.
		// specs/004-factory-console.md:61
		if tokens, ok := r["tokens"].(map[string]any); ok {
			input, _ := tokens["input_tokens"].(json.Number)
			output, _ := tokens["output_tokens"].(json.Number)
			a.InputTokens, a.OutputTokens = input.String(), output.String()
		}
		a.Digest, _ = r["context_digest"].(string)
		a.Bytes, _ = r["context_payload_bytes"].(json.Number)
		a.Delivery, _ = r["context_delivery"].(string)
		result = append(result, a)
	}
	return result
}

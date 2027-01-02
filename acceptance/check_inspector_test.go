package acceptance_test

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specs/008-verification-evidence.md:39
var _ = Describe("Console check investigation", func() {
	It("keeps each check's own identity and overlapping counts across gaps without exposing raw diagnostics", func(ctx SpecContext) {
		bin, repo := fixture()
		_, base := startReadinessConsole(ctx, bin, repo, "")
		client := &http.Client{Timeout: 5 * time.Second}
		defer client.CloseIdleConnections()
		row := budgetDecode([]byte(checkpointRecord)).(map[string]any)
		const ref = "factory_requirement_v1"
		row[ref] = "SHIP-50"
		head := strings.Repeat("a", 40)
		snap := func(last string) map[string]any {
			return map[string]any{"head": head, "source": strings.Repeat("b", 63) + last, "safety": strings.Repeat("c", 64)}
		}
		row["baseline"], row["snapshot"] = snap("0"), snap("f")
		first := map[string]any{"kind": "check", "outcome": "failed", "exit_code": 1, "diagnostic": "test_failure", "duration_seconds": 58.34,
			ref: "SHIP-50", "snapshot": snap("1"), "command": "PRIVATE", "output": "PRIVATE",
			"changes": map[string]int{"staged": 0, "unstaged": 1, "untracked": 1}}
		last := map[string]any{"kind": "check", "outcome": "completed", "exit_code": 0, "snapshot": snap("2"),
			ref: "SHIP-50", "changes": map[string]int{"staged": 1, "unstaged": 1, "untracked": 0}}
		var position any
		read := func(entries ...any) []any {
			GinkgoHelper()
			row["evidence"] = entries
			data, err := json.Marshal(row)
			Expect(err).NotTo(HaveOccurred())
			writeFixture(filepath.Join(repo, ".factory/loops.json"), []byte(checkpointHistory(string(data))), 0600)
			before := installationSnapshot(repo)
			req, err := http.NewRequestWithContext(ctx, "GET", base.String()+"snapshot", nil)
			Expect(err).NotTo(HaveOccurred())
			resp, err := client.Do(req) // #nosec G704 -- private loopback listener of the compiled fixture.
			Expect(err).NotTo(HaveOccurred())
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(200))
			Expect(string(body)).NotTo(Or(ContainSubstring("PRIVATE"), ContainSubstring(repo), ContainSubstring(snap("f")["source"].(string))))
			Expect(installationSnapshot(repo)).To(Equal(before))
			loop := budgetDecode(body).(map[string]any)["loops"].([]any)[0].(map[string]any)
			position = loop["checkPosition"]
			return loop["checks"].([]any)
		}
		checks := read(first, map[string]any{"kind": "invocation"}, last, map[string]any{"kind": "review"})
		Expect(checks).To(HaveLen(2))
		Expect(position).To(Equal(json.Number("3"))) // A later review leaves the checked position alone.
		gaps := read(nil, nil, nil, nil, nil)
		Expect(position).To(Equal(json.Number("5")))
		Expect(read(nil, nil, nil, nil, nil, nil)).To(Equal(gaps))
		Expect(position).To(Equal(json.Number("6")))
		for i, original := range []map[string]any{last, first} {
			check := checks[i].(map[string]any)
			Expect(check["head"]).To(Equal(head))
			Expect(check["source"]).To(Equal(original["snapshot"].(map[string]any)["source"]))
			Expect(check["requirement"]).To(Equal("SHIP-50"))
			counts, err := json.Marshal(original["changes"])
			Expect(err).NotTo(HaveOccurred())
			Expect(check["changes"]).To(Equal(budgetDecode(counts)))
		}
		Expect(checks[1]).To(HaveKeyWithValue("diagnostic", "test_failure"))
		Expect(checks[1]).To(HaveKeyWithValue("seconds", json.Number("58.34")))
		delete(last, "snapshot")
		Expect(read(last)[0]).NotTo(Or(HaveKey("requirement"), HaveKey("changes")))
		last["snapshot"] = snap("2")
		last["changes"] = map[string]int{"staged": -1, "unstaged": 0, "untracked": 0}
		Expect(read(last)[0]).NotTo(HaveKey("changes"))
		last[ref] = "PRIVATE"
		Expect(read(last)[0]).NotTo(HaveKey("requirement"))
		last["harness"] = "claude"
		for _, invalid := range []any{last, nil, map[string]any{"kind": "PRIVATE"}, map[string]any{"kind": "check", "outcome": "completed", "exit_code": 1}} {
			got := read(first, invalid)
			Expect(got).To(HaveLen(2))
			Expect(got[0]).To(Equal(map[string]any{"outcome": "unknown"}))
		}
	})
})

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/anoop2811/software-factory-template/internal/telemetry"
	"github.com/ncruces/go-sqlite3/driver"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specs/004-factory-console.md:70
var _ = Describe("Local telemetry imports", func() {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	var root, ledger, database string
	BeforeEach(func() {
		root = GinkgoT().TempDir()
		state := filepath.Join(root, ".factory")
		Expect(os.Mkdir(state, 0700)).To(Succeed())
		ledger = filepath.Join(state, "budget.json")
		database = filepath.Join(state, "telemetry.sqlite")
	})
	run := func(id string, offset int) map[string]any {
		return map[string]any{
			"id": id, "session": "s", "task": "t", "harness": "codex", "role": "implementer",
			"status": "completed", "outcome": "completed", "elapsed_seconds": 2, "reserved_seconds": 10,
			"attempt": 1, "owner_pid": 1, "complete": true, "warnings": []string{}, "model": "",
			"started_at": now.AddDate(0, 0, offset).Format(time.RFC3339), "ended_at": "end", "source": "client",
		}
	}
	write := func(runs ...map[string]any) {
		GinkgoHelper()
		data, err := json.Marshal(map[string]any{"schema": 1, "runs": runs})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(ledger, data, 0600)).To(Succeed())
	}
	legacy := func(ctx SpecContext, populated bool) {
		GinkgoHelper()
		db, err := driver.Open(database)
		Expect(err).NotTo(HaveOccurred())
		_, err = db.ExecContext(ctx, `CREATE TABLE runs (
 id BLOB PRIMARY KEY CHECK(length(id)=32),
 day TEXT NOT NULL CHECK(length(day)=10 AND day=date(day)),
 harness TEXT NOT NULL CHECK(harness IN ('codex','claude','opencode')),
 outcome TEXT NOT NULL CHECK(outcome IN ('completed','failed','interrupted','timeout','output_limit','launch_error')),
 seconds REAL NOT NULL CHECK(seconds>=0),
 estimate REAL CHECK(estimate>=0)
) STRICT, WITHOUT ROWID`)
		Expect(err).NotTo(HaveOccurred())
		if populated {
			_, err = db.ExecContext(ctx, `INSERT INTO runs VALUES(zeroblob(32),'2026-02-28','codex','completed',11,NULL)`)
			Expect(err).NotTo(HaveOccurred())
		}
		Expect(db.Close()).To(Succeed())
	}
	It("publishes an empty schema upgrade once even without an operational ledger", func(ctx SpecContext) {
		legacy(ctx, false)
		_, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		first, err := os.Stat(database)
		Expect(err).NotTo(HaveOccurred())
		db, err := driver.Open(database)
		Expect(err).NotTo(HaveOccurred())
		var count int
		Expect(db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('runs') WHERE name IN ('input_tokens','output_tokens')").Scan(&count)).To(Succeed())
		Expect(db.Close()).To(Succeed())
		Expect(count).To(Equal(2))
		_, err = telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		second, err := os.Stat(database)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.SameFile(first, second)).To(BeTrue())
	})
	It("preserves rotated totals from the original six-column database across upgrade and reopen", func(ctx SpecContext) {
		legacy(ctx, true)
		today := run("new", 0)
		today["tokens"] = map[string]any{"input_tokens": 21, "output_tokens": json.Number("-0")}
		write(today)
		for range 2 {
			got, err := telemetry.Sync(ctx, root, now, 90)
			Expect(err).NotTo(HaveOccurred())
			Expect(got.Days).To(Equal([]telemetry.Day{
				{Day: "2026-03-01", Runs: 1, Seconds: 2, InputKnown: 1, InputTokens: "21", OutputKnown: 1, OutputTokens: "0"},
				{Day: "2026-02-28", Runs: 1, Seconds: 11},
			}))
		}
	})
	It("rejects malformed ledger counters before offline recording and preserves the last readable image", func(ctx SpecContext) {
		current := time.Now().UTC()
		row := run("valid", 0)
		row["started_at"] = current.Format(time.RFC3339)
		write(row)
		telemetry.Record(ctx, root, nil)
		original, err := os.ReadFile(database)
		Expect(err).NotTo(HaveOccurred())
		for _, bad := range []any{"abc", "+5", "007", -1, 0.5} {
			row["tokens"] = map[string]any{"input_tokens": bad}
			write(row)
			telemetry.Record(ctx, root, nil)
			Expect(os.ReadFile(database)).To(Equal(original))
		}
		Expect(os.Remove(ledger)).To(Succeed())
		report, err := telemetry.Sync(ctx, root, current, 90)
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Days).To(HaveLen(1))
		Expect(report.Days[0].InputKnown).To(BeZero())
	})
	It("attempts bounded recording for an already-published interrupted run", func(ctx SpecContext) {
		item := run("interrupted", 0)
		item["started_at"] = time.Now().UTC().Format(time.RFC3339)
		item["outcome"] = "interrupted"
		write(item)
		ended, cancel := context.WithCancel(ctx)
		cancel()
		telemetry.Record(ended, root, nil)
		Expect(os.Remove(ledger)).To(Succeed())
		report, err := telemetry.Sync(ctx, root, time.Now(), 90)
		Expect(err).NotTo(HaveOccurred())
		Expect(report.Days).To(HaveLen(1))
		Expect(report.Days[0].Unsuccessful).To(Equal(1))
	})
	It("retains exactly 90 UTC dates and distinguishes missing costs from zero", func(ctx SpecContext) {
		active := run("active", 0)
		active["status"], active["outcome"], active["ended_at"], active["complete"] = "active", "running", nil, false
		unknown := run("missing", 0)
		unknown["started_at"] = ""
		today := run("today", 0)
		today["started_at"], today["estimated_usd"] = "2026-03-02T00:30:00+02:00", 0
		write(run("old", -90), run("boundary", -89), run("future", 1), today, active, unknown)
		report, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		zero := 0.0
		Expect(report).To(Equal(telemetry.Report{Retention: 90, Skipped: 2, Days: []telemetry.Day{
			{Day: "2026-03-01", Runs: 1, Seconds: 2, Known: 1, Estimate: &zero},
			{Day: "2025-12-02", Runs: 1, Seconds: 2},
		}}))
		Expect(os.Remove(ledger)).To(Succeed())
		next, err := telemetry.Sync(ctx, root, now.AddDate(0, 0, 1), 90)
		Expect(err).NotTo(HaveOccurred())
		Expect(next.Days).To(Equal(report.Days[:1]))
	})
	It("serializes concurrent imports across sectors and applies a corrected run once", func(ctx SpecContext) {
		runs := make([]map[string]any, 1200)
		for i := range runs {
			runs[i] = run(fmt.Sprintf("run-%d", i), 0)
		}
		write(runs...)
		results := make(chan error, 2)
		for range 2 {
			go func() { _, err := telemetry.Sync(ctx, root, now, 90); results <- err }()
		}
		for range 2 {
			Expect(<-results).To(Succeed())
		}
		info, err := os.Stat(database)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Size()).To(BeNumerically(">", 65536))
		runs[0]["outcome"], runs[0]["elapsed_seconds"] = "timeout", 9
		write(runs[0])
		result, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Days).To(Equal([]telemetry.Day{{Day: "2026-03-01", Runs: 1200, Seconds: 2407, Unsuccessful: 1}}))
	}, SpecTimeout(30*time.Second))
	It("withdraws explicitly corrected records but keeps rotated runs", func(ctx SpecContext) {
		write(run("current", 0), run("changed", 0), run("rotated", 0))
		_, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		active := run("current", 0)
		active["status"], active["outcome"], active["ended_at"], active["complete"] = "active", "running", nil, false
		write(active, run("changed", 1))
		got, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		Expect(got.Skipped).To(Equal(1))
		Expect(got.Days).To(Equal([]telemetry.Day{{Day: "2026-03-01", Runs: 1, Seconds: 2}}))
	})
	It("rejects an invalid stored day before retention can erase it", func(ctx SpecContext) {
		write(run("valid", 0))
		_, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		original, err := os.ReadFile(database)
		Expect(err).NotTo(HaveOccurred())
		broken := bytes.ReplaceAll(original, []byte("2026-03-01"), []byte("not-a-date"))
		Expect(broken).NotTo(Equal(original))
		Expect(os.WriteFile(database, broken, 0600)).To(Succeed())
		_, err = telemetry.Sync(ctx, root, now, 90)
		Expect(err).To(HaveOccurred())
		Expect(os.ReadFile(database)).To(Equal(broken))
	})
	It("preserves the image on invalid input and refuses redirected storage", func(ctx SpecContext) {
		_, err := telemetry.Sync(ctx, root, now, 90)
		Expect(err).NotTo(HaveOccurred())
		original, err := os.ReadFile(database)
		Expect(err).NotTo(HaveOccurred())
		for _, key := range []string{"estimated_usd", "elapsed_seconds"} {
			malformed := run("bad-number", 0)
			malformed[key] = "not a measurement"
			write(malformed)
			_, err = telemetry.Sync(ctx, root, now, 90)
			Expect(err).To(HaveOccurred())
			Expect(os.ReadFile(database)).To(Equal(original))
		}
		write(map[string]any{"id": "bad"})
		_, err = telemetry.Sync(ctx, root, now, 90)
		Expect(err).To(HaveOccurred())
		Expect(os.ReadFile(database)).To(Equal(original))
		write(run("new", 0))
		target := filepath.Join(root, "saved")
		Expect(os.Rename(database, target)).To(Succeed())
		Expect(os.Symlink(target, database)).To(Succeed())
		_, err = telemetry.Sync(ctx, root, now, 90)
		Expect(err).To(HaveOccurred())
		Expect(os.ReadFile(target)).To(Equal(original))
	})
})

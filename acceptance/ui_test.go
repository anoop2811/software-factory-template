package acceptance_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Read-only Factory Console", func() {
	// specs/004-factory-console.md:57
	It("validates arguments before listening", func() {
		root, cwd := fixture()
		out := publicCommand(root, cwd, "ui", []string{"--help"}, nil)
		Expect(out.status).To(BeZero(), out.stderr)
		Expect(out.stdout).To(ContainSubstring("factory ui"))
		Expect(out.stdout).To(And(ContainSubstring("--history"), ContainSubstring("--no-history"), ContainSubstring("FACTORY_HISTORY_DAYS")))
		for _, arg := range []string{"--host=0.0.0.0", "outside"} {
			result := publicCommand(root, cwd, "ui", []string{arg}, nil)
			Expect(result.status).To(Equal(2))
			Expect(result.stdout).To(BeEmpty())
		}
	})

	// specs/004-factory-console.md:23
	It("serves only private read-only snapshots and exits on interruption", func(ctx SpecContext) {
		root, cwd := fixture()
		cmd := exec.CommandContext(ctx, filepath.Join(root, "factory"), "ui", "--no-history") // #nosec G204 -- fixed fixture binary
		cmd.Dir = cwd
		cmd.Env = []string{"PATH=/usr/bin:/bin"}
		session, err := gexec.Start(cmd, nil, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { session.Kill().Wait(5 * time.Second) })
		const address = `http://127\.0\.0\.1:[0-9]+/[a-f0-9]{48}/`
		Eventually(session.Out, 5*time.Second).Should(gbytes.Say(address))
		raw := regexp.MustCompile(address).FindString(string(session.Out.Contents()))
		Expect(raw).NotTo(BeEmpty())
		base, err := url.Parse(raw)
		Expect(err).NotTo(HaveOccurred())
		client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
		get := func(method, path, host, origin string, code int) string {
			GinkgoHelper()
			req, err := http.NewRequestWithContext(ctx, method, base.Scheme+"://"+base.Host+path, nil)
			Expect(err).NotTo(HaveOccurred())
			if host != "" {
				req.Host = host
			}
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			resp, err := client.Do(req) // #nosec G704 -- ephemeral loopback listener of the test process
			Expect(err).NotTo(HaveOccurred())
			defer func() { Expect(resp.Body.Close()).To(Succeed()) }()
			body, err := io.ReadAll(resp.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(code))
			Expect(resp.Header.Get("Access-Control-Allow-Origin")).To(BeEmpty())
			if code == 200 {
				types := map[string]string{"console.css": "text/css", "console.js": "text/javascript", "checks.js": "text/javascript", "NOTICE.txt": "text/plain", "snapshot": "application/json", "": "text/html"}
				Expect(resp.Header.Get("Content-Type")).To(HavePrefix(types[strings.TrimPrefix(path, base.Path)]))
				Expect(resp.Header.Get("Cache-Control")).To(ContainSubstring("no-store"))
				Expect(resp.Header.Get("Content-Security-Policy")).To(ContainSubstring("frame-ancestors 'none'"))
			}
			return string(body)
		}
		Expect(get("GET", base.Path, "", "", 200)).To(ContainSubstring("Factory Console"))
		for _, asset := range []string{"console.css", "console.js", "checks.js", "NOTICE.txt"} {
			want, err := os.ReadFile(filepath.Join("..", "internal", "uicmd", "web", asset))
			Expect(err).NotTo(HaveOccurred())
			Expect(get("GET", base.Path+asset, "", "", 200)).To(Equal(string(want)))
		}
		data := base.Path + "snapshot"
		Expect(get("GET", data, "", "", 200)).To(MatchJSON(`{"runs":[],"loops":[],"unavailable":[]}`))
		_, err = os.Stat(filepath.Join(cwd, ".factory"))
		Expect(os.IsNotExist(err)).To(BeTrue())
		// specs/004-factory-console.md:24
		state := filepath.Join(cwd, ".factory")
		Expect(os.Mkdir(state, 0700)).To(Succeed())
		a, b := budgetRow("one"), budgetRow("two")
		a["task"], a["session"], a["extension"], a["model"] = "t", "s", "private-data", "private-model"
		a["context_digest"], a["context_delivery"], a["context_payload_bytes"] = strings.Repeat("f", 64), "written", 619
		a["process_pid"] = 123
		// specs/004-factory-console.md:61
		a["tokens"] = map[string]any{"input_tokens": json.Number("9007199254740993"), "output_tokens": 0, "private_counter": 42}
		b["tokens"] = nil
		b["task"], b["outcome"], b["estimated_usd"] = "t", "interrupted", nil
		ledger := budgetHistory(a, b)
		writeFixture(filepath.Join(state, "budget.json"), ledger, 0600)
		var checkpoint map[string]any
		Expect(json.Unmarshal([]byte(checkpointRecord), &checkpoint)).To(Succeed())
		checkpoint["uncertain"], checkpoint["prompt"] = true, "secret-text"
		checkpoint["evidence"] = []any{
			map[string]any{"kind": "check", "outcome": "completed", "exit_code": 0, "duration_seconds": 0},
			map[string]any{"kind": "check", "command": "secret-text", "exit_code": 1, "outcome": "failed", "duration_seconds": 58.34},
			map[string]any{"kind": "check", "command": "secret-text", "exit_code": 2, "outcome": "failed", "duration_seconds": 5, "diagnostic": "test_failure"},
			map[string]any{"kind": "check", "exit_code": 3, "outcome": "failed", "duration_seconds": 1, "diagnostic": "secret-text"},
			map[string]any{"kind": "check", "exit_code": "secret-text", "outcome": "secret-text", "duration_seconds": 1},
			map[string]any{"kind": "check", "outcome": "failed", "duration_seconds": "secret-text", "exit_code": 137},
			map[string]any{"kind": "check", "outcome": "timeout", "exit_code": -9},
		}
		writeCheckpoint := func(row map[string]any) {
			GinkgoHelper()
			record, err := json.Marshal(row)
			Expect(err).NotTo(HaveOccurred())
			writeFixture(filepath.Join(state, "loops.json"), []byte(checkpointHistory(string(record))), 0600)
		}
		writeCheckpoint(checkpoint)
		body := get("GET", data, "", "", 200)
		Expect(body).NotTo(MatchRegexp("private-data|private-model|secret-text|owner_pid|process_pid|policy|prompt|extension"))
		var snapshot struct{ Runs, Loops []map[string]any }
		Expect(json.Unmarshal([]byte(body), &snapshot)).To(Succeed())
		Expect(snapshot.Runs).To(HaveLen(2))
		Expect(snapshot.Runs[0]).To(HaveKeyWithValue("delivery", "written"))
		Expect(snapshot.Runs[0]).To(HaveKeyWithValue("inputTokens", "9007199254740993"))
		Expect(snapshot.Runs[0]).To(HaveKeyWithValue("outputTokens", "0"))
		Expect(body).NotTo(ContainSubstring("private_counter"))
		Expect(snapshot.Runs[1]).NotTo(HaveKey("inputTokens"))
		Expect(snapshot.Runs[0]).To(HaveKeyWithValue("bytes", BeNumerically("==", 619)))
		Expect(snapshot.Runs[0]).To(HaveKeyWithValue("session", "s"))
		Expect(snapshot.Runs[1]).To(HaveKeyWithValue("session", "session"))
		Expect(snapshot.Runs[1]).To(HaveKeyWithValue("outcome", "interrupted"))
		Expect(snapshot.Runs[1]["estimate"]).To(BeNil())
		Expect(snapshot.Loops).To(HaveLen(1))
		Expect(snapshot.Loops[0]["checks"]).To(Equal([]any{
			map[string]any{"exitCode": float64(-9), "outcome": "timeout", "diagnostic": "deadline"},
			map[string]any{"exitCode": float64(137), "outcome": "failed"},
			map[string]any{"outcome": "unknown"},
			map[string]any{"exitCode": float64(3), "outcome": "failed", "seconds": float64(1)},
			map[string]any{"exitCode": float64(2), "outcome": "failed", "seconds": float64(5), "diagnostic": "test_failure"},
		}))

		Expect(snapshot.Loops[0]).To(HaveKeyWithValue("uncertain", true))
		for _, test := range []struct {
			method, path, host, origin string
			status                     int
		}{
			{"GET", "/snapshot", "", "", 404}, {"GET", data, "bad.example", "", 403}, {"GET", data, "", "https://bad.example", 403},
			{"POST", data, "", "", 405}, {"GET", base.Path + "../budget.json", "", "", 404},
			{"GET", base.Path + "policy.js", "", "", 404}, {"POST", base.Path + "preview", "", "", 405},
			{"GET", base.Path + "theme.js", "", "", 404},
		} {
			Expect(get(test.method, test.path, test.host, test.origin, test.status)).NotTo(ContainSubstring("interrupted"))
		}
		// specs/004-factory-console.md:26
		// Valid JSON with an invalid schema or identifier must fail at the
		// store boundary before it can reach a card or a copyable command.
		for _, change := range []func(map[string]any){
			func(row map[string]any) { delete(row, "elapsed_seconds") },
			func(row map[string]any) { row["elapsed_seconds"] = nil },
			func(row map[string]any) { delete(row, "context_payload_bytes") },
			func(row map[string]any) { row["context_payload_bytes"] = 0 },
			func(row map[string]any) { row["session"] = "bad;session" },
		} {
			bad := maps.Clone(a)
			change(bad)
			writeFixture(filepath.Join(state, "budget.json"), budgetHistory(bad), 0600)
			partial := get("GET", data, "", "", 200)
			Expect(partial).To(ContainSubstring(`"runs":[]`))
			Expect(partial).To(ContainSubstring(`"unavailable":["budget"]`))
			Expect(partial).To(ContainSubstring(`"uncertain":true`))
		}
		writeFixture(filepath.Join(state, "budget.json"), ledger, 0600)
		for _, change := range []func(map[string]any){
			func(row map[string]any) { delete(row, "uncertain") },
			func(row map[string]any) { delete(row, "phase") },
			func(row map[string]any) { row["attempts"] = "one" },
			func(row map[string]any) { row["task"] = "bad;task" },
		} {
			bad := maps.Clone(checkpoint)
			change(bad)
			writeCheckpoint(bad)
			partial := get("GET", data, "", "", 200)
			Expect(partial).To(ContainSubstring(`"loops":[]`))
			Expect(partial).To(ContainSubstring(`"unavailable":["loops"]`))
			Expect(partial).To(ContainSubstring(`"bytes":619`))
		}
		writeFixture(filepath.Join(state, "loops.json"), []byte("bad-private-data"), 0600)
		partial := get("GET", data, "", "", 200)
		Expect(partial).To(ContainSubstring(`"unavailable":["loops"]`))
		Expect(partial).To(ContainSubstring("interrupted"))
		Expect(partial).NotTo(ContainSubstring("bad-private-data"))
		original, err := os.ReadFile(filepath.Join(state, "budget.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(original).To(Equal([]byte(ledger)))
		Expect(os.Remove(filepath.Join(state, "budget.json"))).To(Succeed())
		Expect(os.Symlink(filepath.Join(state, "loops.json"), filepath.Join(state, "budget.json"))).To(Succeed())
		Expect(get("GET", data, "", "", 200)).To(MatchJSON(`{"runs":[],"loops":[],"unavailable":["budget","loops"]}`))
		session.Signal(syscall.SIGTERM)
		Eventually(session, 5*time.Second).Should(gexec.Exit(0))
	}, SpecTimeout(25*time.Second))
})

// specs/004-factory-console.md:70
var _ = Describe("Factory Console history", func() {
	It("records completed runs without a UI and preserves the CLI contract when storage fails or is disabled", func() {
		root, cwd := budgetCLIFixture()
		db := filepath.Join(root, ".factory", "telemetry.sqlite")
		run := func(task string, extra ...string) {
			GinkgoHelper()
			out := budgetCLILive(root, cwd, []string{"run", "--session=s", "--task=" + task, "--harness=claude", "--role=reviewer", "--prompt-file=prompt.txt", "--json"}, extra...)
			Expect(out.status).To(BeZero(), "%+v", out)
			Expect(out.stderr).To(BeEmpty())
			Expect(out.stdout).NotTo(ContainSubstring("PRIVATE_"))
		}
		run("disabled", "FACTORY_HISTORY_DAYS=0")
		_, err := os.Stat(db)
		Expect(os.IsNotExist(err)).To(BeTrue())
		run("enabled")
		image, err := os.ReadFile(db)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(image)).To(HavePrefix("SQLite format 3"))
		Expect(image).NotTo(ContainSubstring("PRIVATE_"))
		writeFixture(db, []byte("corrupt"), 0600)
		run("broken")
		Expect(os.ReadFile(db)).To(Equal([]byte("corrupt")))
	})
	It("records bounded loop usage while the UI is closed", func() {
		root, cwd, checkout, environment := boundedFixture()
		out := boundedCommand(root, cwd, checkout, false, boundedArgs("run", "claude", cwd), environment...)
		Expect(out.status).To(BeZero(), "%+v", out)
		Expect(os.ReadFile(filepath.Join(checkout, ".factory", "telemetry.sqlite"))).To(HavePrefix("SQLite format 3"))
	})
	It("retains only a category for recognizable check output", func() {
		root, cwd, checkout := loopFixture()
		out := boundedCommand(root, cwd, checkout, false, []string{"run", "--session=s", "--task=t", "--harness=codex", "--json"}, "FACTORY_LOOP_CHECK_COMMAND=printf -- '--- FAIL: %s (0.1s)' \"$SENSITIVE_CASE\" >&2; exit 1", "SENSITIVE_CASE=private-test-name")
		Expect(out.status).To(Equal(2), "%+v", out)
		Expect(out.stdout).To(ContainSubstring(`"diagnostic":"test_failure"`))
		Expect(out.stdout).NotTo(ContainSubstring("private-test-name"))
		out = boundedCommand(root, cwd, checkout, false, []string{"run", "--session=s", "--task=missing", "--harness=codex", "--json"}, "FACTORY_LOOP_CHECK_COMMAND=factory-intentionally-absent-check-binary")
		Expect(out.status).To(Equal(2), "%+v", out)
		Expect(out.stdout).To(ContainSubstring(`"diagnostic":"command_missing"`))
		out = boundedCommand(root, cwd, checkout, false, []string{"run", "--session=s", "--task=deadline", "--harness=codex", "--json"}, "FACTORY_LOOP_CHECK_COMMAND=printf 'context deadline exceeded' >&2; exit 1")
		Expect(out.status).To(Equal(2), "%+v", out)
		Expect(out.stdout).To(ContainSubstring(`"diagnostic":"deadline"`))
	})

	It("retains daily totals locally across restarts and ledger rotation without changing the live records", func(ctx SpecContext) {
		root, cwd := fixture()
		state := filepath.Join(cwd, ".factory")
		Expect(os.Mkdir(state, 0700)).To(Succeed())
		path := filepath.Join(state, "budget.json")
		db := filepath.Join(state, "telemetry.sqlite")
		day := time.Now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)
		a, b := budgetRow("private-run-one"), budgetRow("private-run-two")
		for _, run := range []map[string]any{a, b} {
			run["started_at"] = day + "T12:00:00Z"
			run["session"] = "private-session"
			run["model"] = "private-model"
			run["task"] = "private-task"
		}
		a["tokens"] = map[string]any{"input_tokens": json.Number("9007199254740993"), "output_tokens": 0}
		b["estimated_usd"], b["outcome"] = nil, "failed"
		original := budgetHistory(a, b)
		writeFixture(path, original, 0600)
		var held *os.File
		snapshot := func(env ...string) []byte {
			GinkgoHelper()
			cmd := exec.CommandContext(ctx, filepath.Join(root, "factory"), "ui") // #nosec G204 -- compiled fixture
			cmd.Dir = cwd
			cmd.Env = append([]string{"PATH=/usr/bin:/bin"}, env...)
			proc, err := gexec.Start(cmd, nil, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			defer func() { proc.Kill().Wait(5 * time.Second) }()
			const address = `http://127\.0\.0\.1:[0-9]+/[a-f0-9]{48}/`
			Eventually(proc.Out, 12*time.Second).Should(gbytes.Say(address))
			url := regexp.MustCompile(address).FindString(string(proc.Out.Contents())) + "snapshot"
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			Expect(err).NotTo(HaveOccurred())
			client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
			read := func() []byte {
				GinkgoHelper()
				res, err := client.Do(req) // #nosec G704 -- compiled test server on IPv4 loopback
				Expect(err).NotTo(HaveOccurred())
				defer func() { Expect(res.Body.Close()).To(Succeed()) }()
				Expect(res.StatusCode).To(Equal(http.StatusOK))
				body, err := io.ReadAll(res.Body)
				Expect(err).NotTo(HaveOccurred())
				return body
			}
			if held != nil {
				initial := string(read())
				Expect(initial).To(ContainSubstring(`"loading":true`))
				Expect(initial).To(ContainSubstring("private-run-one"))
				Expect(syscall.Flock(int(held.Fd()), syscall.LOCK_UN)).To(Succeed())
				held = nil
			}
			var body []byte
			Eventually(func() string { body = read(); return string(body) }, 12*time.Second, 50*time.Millisecond).ShouldNot(ContainSubstring(`"loading":true`))
			proc.Signal(syscall.SIGTERM)
			Eventually(proc, 5*time.Second).Should(gexec.Exit(0))
			return body
		}
		for _, value := range []string{"0", "oops", "-1", "366"} {
			Expect(string(snapshot("FACTORY_HISTORY_DAYS=" + value))).NotTo(ContainSubstring(`"history":`))
			_, err := os.Stat(db)
			Expect(os.IsNotExist(err)).To(BeTrue())
		}
		check := func() {
			GinkgoHelper()
			var data struct {
				History struct{ Days []map[string]any }
			}
			Expect(json.Unmarshal(snapshot(), &data)).To(Succeed())
			Expect(data.History.Days).To(HaveLen(1))
			Expect(data.History.Days[0]).To(Equal(map[string]any{"day": day, "runs": float64(2), "unsuccessful": float64(1), "seconds": float64(2), "known": float64(1), "estimate": 0.1, "inputTokens": "9007199254740995", "outputTokens": "0", "inputKnown": float64(2), "outputKnown": float64(1)}))
		}
		lock, err := os.OpenFile(filepath.Join(state, "telemetry.lock"), os.O_CREATE|os.O_RDWR, 0600)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(lock.Close)
		Expect(syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)).To(Succeed())
		held = lock
		check()
		image, err := os.ReadFile(db)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(image)).To(HavePrefix("SQLite format 3\x00"))
		Expect(image).NotTo(ContainSubstring("private-"))
		info, err := os.Stat(db)
		Expect(err).NotTo(HaveOccurred())
		Expect(info.Mode().Perm()).To(Equal(os.FileMode(0600)))
		check()
		after, err := os.Stat(db)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.SameFile(info, after)).To(BeTrue(), "identical imports should not republish the image")
		Expect(os.ReadFile(path)).To(Equal([]byte(original)))
		Expect(os.Remove(path)).To(Succeed())
		check()
		Expect(string(snapshot("FACTORY_HISTORY_DAYS=1"))).To(ContainSubstring(`"days":[]`))
		writeFixture(path, original, 0600)
		writeFixture(db, []byte("foreign history"), 0600)
		body := snapshot()
		Expect(body).To(ContainSubstring(`"unavailable":true`))
		Expect(body).To(ContainSubstring(`"retention":90`))
		Expect(body).To(ContainSubstring("private-run-one"))
		Expect(os.ReadFile(db)).To(Equal([]byte("foreign history")))
	}, SpecTimeout(60*time.Second))
})

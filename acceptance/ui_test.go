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
		for _, arg := range []string{"--host=0.0.0.0", "outside"} {
			result := publicCommand(root, cwd, "ui", []string{arg}, nil)
			Expect(result.status).To(Equal(2))
			Expect(result.stdout).To(BeEmpty())
		}
	})

	// specs/004-factory-console.md:23
	It("serves only private read-only snapshots and exits on interruption", func(ctx SpecContext) {
		root, cwd := fixture()
		cmd := exec.CommandContext(ctx, filepath.Join(root, "factory"), "ui") // #nosec G204 -- fixed fixture binary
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
				types := map[string]string{"console.css": "text/css", "console.js": "text/javascript", "snapshot": "application/json", "": "text/html"}
				Expect(resp.Header.Get("Content-Type")).To(HavePrefix(types[strings.TrimPrefix(path, base.Path)]))
				Expect(resp.Header.Get("Cache-Control")).To(ContainSubstring("no-store"))
				Expect(resp.Header.Get("Content-Security-Policy")).To(ContainSubstring("frame-ancestors 'none'"))
			}
			return string(body)
		}
		Expect(get("GET", base.Path, "", "", 200)).To(ContainSubstring("Factory Console"))
		for _, asset := range []string{"console.css", "console.js"} {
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
		Expect(snapshot.Loops[0]).To(HaveKeyWithValue("uncertain", true))
		for _, test := range []struct {
			method, path, host, origin string
			status                     int
		}{
			{"GET", "/snapshot", "", "", 404}, {"GET", data, "bad.example", "", 403}, {"GET", data, "", "https://bad.example", 403},
			{"POST", data, "", "", 405}, {"GET", base.Path + "../budget.json", "", "", 404},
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

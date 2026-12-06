package acceptance_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func searchSource(id, path, description string, metadata ...string) string {
	fields := []string{fmt.Sprintf(`"id":%q,"path":%q,"description":%q,"kind":"source"`, id, path, description)}
	return "{" + strings.Join(append(fields, metadata...), ",") + "}"
}

type searchPayload struct {
	Items []struct {
		Text      string
		Citations []struct{ ID, Path string }
	}
}

func searchItems(p fileContextEnvelope) searchPayload {
	GinkgoHelper()
	var body searchPayload
	Expect(json.Unmarshal(p.Payload, &body)).To(Succeed())
	Expect(p.Payload).To(HaveLen(p.PayloadBytes))
	return body
}

var _ = Describe("Scoped context search", func() {
	var project, catalogs string
	var cli func(...string) cliResult
	var preview func(string) cliResult
	BeforeEach(func() {
		var owner string
		var env map[string]string
		project, owner, _, env = sourceBudgetNativeFixture()
		catalogs = `["team.json"]`
		cli = func(args ...string) cliResult {
			return handoffNativeExactProcess(project, env, "", filepath.Join(owner, "factory"), args...)
		}
		preview = func(fields string) cliResult {
			writeContextFixture(project, "task.json", `{"version":1,"catalogs":`+catalogs+","+fields+"}")
			return cli("context", "preview", "--request", "task.json", "--json")
		}
	})

	// per specs/003-task-context-and-skills.md:46
	// per specs/003-task-context-and-skills.md:86
	// per specs/003-task-context-and-skills.md:308
	It("ranks distinct Unicode words in source metadata by scope, score and qualified ID", func() {
		const scoped = `"scope":"apps/pay"`
		const query = `"search":{"query":"Σ κόσμος 42 42","scope":"apps/pay"}`
		entries := []string{
			searchSource("z", "shared/z", "ς ΚΌΣΜΟΣ", scoped),
			searchSource("42", "shared/high", "ς", `"scope":"apps/pay/api"`, `"tags":["κόσμος"]`),
			searchSource("a", "shared/a", "unrelated", scoped, `"tags":["42","42"]`),
			searchSource("sibling", "missing", "ς 42", `"scope":"apps/payment"`),
			searchSource("body", "shared/body", "prefix42", scoped),
			`{"id":"runbook","kind":"skill","path":"missing","description":"42","scope":"apps/pay"}`,
		}
		writeContextFixture(project, "team.json", skillCatalog("team", entries...))
		writeContextFixture(project, "other.json", skillCatalog("other", searchSource("z-other", "shared/b", "42", scoped)))
		catalogs = `["team.json","other.json"]`
		for _, path := range []string{"shared/high", "shared/a", "shared/b", "shared/z", "shared/body"} {
			writeContextFixture(project, path, "42 body of "+path)
		}
		imageGit(project, "add", "shared")
		p := fileContextJSON(preview(query))
		body := searchItems(p)
		Expect(body.Items).To(HaveLen(4))
		Expect(p.Included).To(HaveLen(4))
		for i, id := range []string{"team:42", "team:z", "other:z-other", "team:a"} {
			Expect(body.Items[i].Citations).To(HaveLen(1))
			Expect(body.Items[i].Citations[0].ID).To(Equal(id))
			Expect(p.Included[i].Reason).To(Equal("search"))
			Expect(p.Included[i].ItemIndex).To(Equal(i))
			Expect(p.Included[i].Rank).To(Equal(i + 1))
		}
		Expect(p.Omitted).To(BeEmpty())
		same := fileContextJSON(preview(strings.Replace(query, "Σ κόσμος 42 42", "Σ κόσμος 42", 1)))
		Expect(same.Payload).To(Equal(p.Payload))
		Expect(same.Digest).NotTo(Equal(p.Digest))
	})

	// per specs/003-task-context-and-skills.md:46
	// per specs/003-task-context-and-skills.md:96
	// per specs/003-task-context-and-skills.md:105
	It("retains required evidence, charges an alias citation and continues after an oversized ranked match", func() {
		writeContextFixture(project, "team.json", skillCatalog("team",
			searchSource("required", "shared.md", "release"),
			searchSource("alias", "shared.md", "release"),
			searchSource("big", "big.md", "release policy"),
			searchSource("small", "small.md", "release")))
		writeContextFixture(project, "shared.md", "required\n")
		writeContextFixture(project, "big.md", strings.Repeat("x", 32768))
		writeContextFixture(project, "small.md", "ok\n")
		imageGit(project, "add", "shared.md", "big.md", "small.md")
		const pick = `"select":[{"source":"team:required"}]`
		run := func(budget int) fileContextEnvelope {
			return fileContextJSON(preview(fmt.Sprintf(`%s,"search":{"query":"release policy"},"max_bytes":%d`, pick, budget)))
		}
		full := run(32768)
		items := searchItems(full)
		Expect(items.Items).To(HaveLen(2))
		Expect(items.Items[0].Text).To(Equal("required\n"))
		Expect(items.Items[0].Citations).To(HaveLen(2))
		Expect(items.Items[0].Citations[0].ID).To(Equal("team:required"))
		Expect(items.Items[0].Citations[1].ID).To(Equal("team:alias"))
		Expect(items.Items[1].Text).To(Equal("ok\n"))
		Expect(full.Included[0].Reason).To(Equal("explicit"))
		Expect(full.Omitted).To(HaveLen(1))
		Expect(searchOmissions(full)).To(Equal(map[string]string{"team:big": "byte_limit"}))
		Expect(run(full.PayloadBytes).Payload).To(Equal(full.Payload))
		small := run(full.PayloadBytes - 1)
		Expect(searchItems(small).Items).To(HaveLen(1))
		Expect(searchOmissions(small)).To(Equal(map[string]string{"team:big": "byte_limit", "team:small": "byte_limit"}))
		explicit := fileContextJSON(preview(pick))
		exact := run(explicit.PayloadBytes)
		Expect(exact.Payload).To(Equal(explicit.Payload))
		Expect(searchOmissions(exact)).To(Equal(map[string]string{"team:alias": "byte_limit", "team:big": "byte_limit", "team:small": "byte_limit"}))
		fileContextRefusal(preview(fmt.Sprintf(`%s,"search":{"query":"release"},"max_bytes":%d`, pick, explicit.PayloadBytes-1)))
	})

	// per specs/003-task-context-and-skills.md:46
	// per specs/003-task-context-and-skills.md:120
	// per specs/003-task-context-and-skills.md:189
	It("accounts for stale and ineligible candidates while preserving the explicit untracked policy", func() {
		const protected = "PRIVATE_BODY"
		const query = `"search":{"query":"release","scope":"apps"}`
		const scoped = `"scope":"apps"`
		writeContextFixture(project, "team.json", skillCatalog("team",
			searchSource("draft", "draft.md", "release", scoped),
			searchSource("outside", "contract.md", "release", `"scope":"shared"`),
			searchSource("missing", "gone.md", "release", scoped),
			searchSource("binary", "bytes", "release", scoped),
			searchSource("stale", "pin.md", "release", scoped, `"lines":[1,1]`, `"range_sha256":"`+strings.Repeat("a", 64)+`"`),
			searchSource("included", "ok.md", "release", scoped)))
		for _, path := range []string{"draft.md", "pin.md"} {
			writeContextFixture(project, path, protected)
		}
		writeContextFixture(project, "bytes", protected+"\x00")
		writeContextFixture(project, "ok.md", "tracked evidence")
		writeContextFixture(project, "contract.md", "explicit external scope")
		imageGit(project, "add", "pin.md", "bytes", "ok.md")
		got := preview(query + `,"select":[{"source":"team:outside"}]`)
		p := fileContextJSON(got)
		items := searchItems(p)
		Expect(items.Items).To(HaveLen(2))
		Expect(items.Items[0].Text).To(Equal("explicit external scope"))
		Expect(items.Items[1].Text).To(Equal("tracked evidence"))
		Expect(searchOmissions(p)).To(Equal(map[string]string{"team:draft": "ineligible", "team:missing": "ineligible", "team:binary": "ineligible", "team:stale": "stale_range"}))
		Expect(got.stdout + got.stderr).NotTo(ContainSubstring(protected))
		human := cli("context", "preview", "--request", "task.json")
		Expect(human.status).To(BeZero(), "%s", human.stderr)
		for _, label := range []string{"team:stale", "team:draft", "stale_range", "ineligible"} {
			Expect(human.stdout).To(ContainSubstring(label))
		}
		Expect(human.stdout).NotTo(ContainSubstring(protected))
		// Sharing an explicitly read body must not upgrade its search eligibility.
		direct := fileContextJSON(preview(query + `,"select":[{"file":"draft.md"}]`))
		Expect(searchOmissions(direct)).To(HaveKeyWithValue("team:draft", "ineligible"))
		Expect(searchItems(direct).Items[0].Text).To(Equal(protected))
		fileContextRefusal(preview(query + `,"select":[{"source":"team:stale"}]`))
		if os.Geteuid() != 0 { // root can read mode 000.
			writeContextFixture(project, "team.json", skillCatalog("team",
				searchSource("draft", "draft.md", "draft"), searchSource("tracked", "ok.md", "tracked")))
			for _, name := range []string{"draft.md", "ok.md"} {
				Expect(os.Chmod(filepath.Join(project, name), 0000)).To(Succeed())
			}
			untracked := fileContextJSON(preview(`"search":{"query":"draft"}`))
			Expect(untracked.SearchStatus).To(Equal("no_admitted_matches"))
			Expect(searchOmissions(untracked)).To(Equal(map[string]string{"team:draft": "ineligible"}))
			unreadable := preview(`"search":{"query":"tracked"}`)
			Expect(unreadable.status).To(Equal(1), "%s", unreadable.stderr)
			Expect(unreadable.stdout).To(BeEmpty())
		}
	})

	// per specs/003-task-context-and-skills.md:47
	// per specs/003-task-context-and-skills.md:95
	// per specs/003-task-context-and-skills.md:106
	// per specs/003-task-context-and-skills.md:308
	It("normalizes the root scope, binds the exact query, and blocks stale or empty managed deliveries before reservation", func() {
		writeContextFixture(project, "team.json", skillCatalog("team", searchSource("refund", "rule.md", "Payment contract")))
		writeContextFixture(project, "rule.md", "private refund evidence")
		imageGit(project, "add", "rule.md")
		const query = `"search":{"query":"refund"}`
		before := fileContextJSON(preview(query))
		root := fileContextJSON(preview(`"select":[],"search":{"query":"refund","scope":"."}`))
		Expect(root.Digest).To(Equal(before.Digest))
		run := func(digest string) cliResult {
			args := append([]string{"budget"}, sourceBudgetRunArgs(project, "codex")...)
			return cli(append(args, "--context-request", "task.json", "--expect-context", digest)...)
		}
		checkRefusal := func(digest string) {
			GinkgoHelper()
			refused := run(digest)
			Expect(refused.status).To(Equal(2), "%s", refused.stdout+refused.stderr)
			for _, path := range []string{".factory/budget.json", "native-calls.jsonl"} {
				_, err := os.Stat(filepath.Join(project, path))
				Expect(os.IsNotExist(err)).To(BeTrue(), "%s", path)
			}
		}
		changed := fileContextJSON(preview(`"search":{"query":" REFUND "}`))
		Expect(changed.Payload).To(Equal(before.Payload))
		Expect(changed.Digest).NotTo(Equal(before.Digest))
		checkRefusal(before.Digest)
		empty := fileContextJSON(preview(`"search":{"query":"nomatches"}`))
		Expect(string(empty.Payload)).To(MatchJSON(`{"items":[]}`))
		Expect(empty.Omitted).To(BeEmpty())
		Expect(empty.SearchStatus).To(Equal("no_matches"))
		human := cli("context", "preview", "--request", "task.json")
		Expect(human.status).To(BeZero(), "%s", human.stderr)
		Expect(strings.ToLower(human.stdout)).To(ContainSubstring("match"))
		checkRefusal(empty.Digest)
		for _, bad := range []string{`null`, `{}`, `{"query":""}`, `{"query":"---"}`, `{"query":7}`, `{"query":"x","scope":"../docs"}`, `{"query":"x","scope":null}`, `{"query":"x","scope":"/apps"}`, `{"query":"x","unknown":1}`} {
			fileContextRefusal(preview(`"search":` + bad))
		}
		Expect(fileContextJSON(preview(query)).Digest).To(Equal(before.Digest))
		ok := run(before.Digest)
		Expect(ok.status).To(BeZero(), "%s", ok.stderr)
		Expect(sourceBudgetRecord(project)).To(HaveKeyWithValue("context_digest", before.Digest))
		calls := controllerCalls(project)
		Expect(calls).To(HaveLen(2))
		Expect(calls[1]["stdin"]).To(ContainSubstring(string(before.Payload)))
	})

	// per specs/003-task-context-and-skills.md:153
	// per specs/003-task-context-and-skills.md:467
	// per docs/DECISION_LOG.md:9391
	It("admits 64 matching sources and counts explicit overlaps and ineligible bodies before retrieval", func() {
		const query = `"select":[{"source":"team:id00"}],"search":{"query":"rule"}`
		entries := []string{unopenedEntry, searchSource("nomatch", "absent", "other")}
		for i := range 64 {
			entries = append(entries, searchSource(fmt.Sprintf("id%02d", i), "rule.md", "rule"))
		}
		writeContextFixture(project, "rule.md", "short")
		imageGit(project, "add", "rule.md")
		writeContextFixture(project, "team.json", skillCatalog("team", entries...))
		ok := fileContextJSON(preview(query))
		items := searchItems(ok)
		Expect(items.Items).To(HaveLen(1))
		Expect(items.Items[0].Citations).To(HaveLen(64))
		Expect(ok.Omitted).To(BeEmpty())
		entries = append(entries, searchSource("id64", "absent", "rule"))
		writeContextFixture(project, "team.json", skillCatalog("team", entries...))
		refused := preview(query)
		fileContextRefusal(refused)
		Expect(refused.stderr).To(ContainSubstring("64"))
	})

	// per specs/003-task-context-and-skills.md:153
	// per docs/DECISION_LOG.md:9395
	It("shares the four MiB read budget across required and optional files and keeps trying after a read-limit omission", func() {
		const mib = 1 << 20
		entries := []string{}
		for _, f := range []struct {
			id, path string
			size     int
		}{
			{"a-alias", "required", mib}, {"b-rule", "b", mib}, {"c-binary", "c", mib},
			{"d-rule", "d", mib - 1}, {"e-too-large", "e", 2}, {"f-exact", "f", 1}, {"g-over", "g", 1},
		} {
			data := strings.Repeat("x", f.size)
			switch f.id {
			case "c-binary":
				data = "\x00" + data[1:]
			case "a-alias", "b-rule", "d-rule":
				data = "1\n" + data[2:]
			}
			writeContextFixture(project, f.path, data)
			imageGit(project, "add", "--", f.path)
			entries = append(entries, searchSource(f.id, f.path, "rule", `"lines":[1,1]`))
		}
		writeContextFixture(project, "team.json", skillCatalog("team", entries...))
		p := fileContextJSON(preview(`"select":[{"file":"required","lines":[1,1]}],"search":{"query":"rule"}`))
		items := searchItems(p)
		Expect(items.Items).To(HaveLen(4))
		Expect(items.Items[0].Citations).To(HaveLen(2))
		Expect(items.Items[3].Citations[0].ID).To(Equal("team:f-exact"))
		Expect(searchOmissions(p)).To(Equal(map[string]string{"team:c-binary": "ineligible", "team:e-too-large": "read_limit", "team:g-over": "read_limit"}))
	})

	// per specs/003-task-context-and-skills.md:153
	// per docs/DECISION_LOG.md:9393
	It("bounds expanded qualified candidate identifiers at exactly four MiB", func() {
		const count = 64
		const limit = 4 << 20
		ns := strings.Repeat("n", limit/count-3) // namespace + ':' + two local ID bytes
		entries := make([]string, count)
		for i := range entries {
			entries[i] = searchSource(fmt.Sprintf("%02d", i), "absent", "rule")
		}
		writeContextFixture(project, "team.json", skillCatalog(ns, entries...))
		const query = `"search":{"query":"rule"}`
		p := fileContextJSON(preview(query))
		Expect(p.Omitted).To(HaveLen(count))
		Expect(p.SearchStatus).To(Equal("no_admitted_matches"))
		entries[0] = searchSource("000", "absent", "rule")
		writeContextFixture(project, "team.json", skillCatalog(ns, entries...))
		fileContextRefusal(preview(query))
		// Every possible set of 64 expanded IDs now exceeds the byte limit.
		// The diagnostic should consistently identify the broader query first.
		entries = append(entries, searchSource("extra", "absent", "rule"))
		writeContextFixture(project, "team.json", skillCatalog(ns+"n", entries...))
		both := preview(query)
		fileContextRefusal(both)
		Expect(both.stderr).To(ContainSubstring("64"))
	})
})

func searchOmissions(p fileContextEnvelope) map[string]string {
	GinkgoHelper()
	out := map[string]string{}
	for _, raw := range p.Omitted {
		var e struct {
			ID, Reason string
			Rank       int
		}
		Expect(json.Unmarshal(raw, &e)).To(Succeed())
		Expect(e.Rank).To(BeNumerically(">", 0))
		Expect(out).NotTo(HaveKey(e.ID))
		out[e.ID] = e.Reason
	}
	return out
}

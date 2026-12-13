package acceptance_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Derive the expected bytes from the Git checkout independently of the catalog producer.
func expectCorpusPassage(p fileContextEnvelope, id, path, source string, first, last int) string {
	GinkgoHelper()
	Expect(p.Included).NotTo(BeEmpty())
	Expect(p.Included[0].ItemIndex).To(BeZero())
	var payload struct {
		Items []struct {
			Text      string
			Citations []json.RawMessage
		}
	}
	Expect(json.Unmarshal(p.Payload, &payload)).To(Succeed())
	Expect(payload.Items).NotTo(BeEmpty())
	want := fmt.Sprintf(`{"id":%q,"path":%q,"lines":[%d,%d],"sha256":"%x"}`, id, path, first, last, sha256.Sum256([]byte(source)))
	for _, citations := range [][]json.RawMessage{payload.Items[0].Citations, p.Included[0].Citations} {
		Expect(citations).To(HaveLen(1))
		Expect(string(citations[0])).To(MatchJSON(want))
	}
	lines := strings.SplitAfter(source, "\n")
	Expect(len(lines)).To(BeNumerically(">=", last))
	text := payload.Items[0].Text
	Expect(text).To(Equal(strings.Join(lines[first-1:last], "")))
	return text
}

type corpusBinding struct {
	ID, Path, Description string
	Pin                   string `json:"range_sha256"`
}

func (b corpusBinding) label() string {
	GinkgoHelper()
	if strings.HasPrefix(b.Path, "memory/lessons/") {
		number, _, found := strings.Cut(filepath.Base(b.Path), "-")
		Expect(found).To(BeTrue(), "missing lesson filename separator in %q", b.Path)
		Expect(number).To(MatchRegexp(`^[0-9]{3}$`), "invalid lesson number in %q", b.Path)
		return "Lesson " + number
	}
	title, _, found := strings.Cut(b.Description, " (")
	Expect(found).To(BeTrue(), "missing decision heading separator in %q", b.Description)
	Expect(title).To(MatchRegexp(`^Decision [0-9]+$`), "invalid decision title in %q", b.Description)
	return title
}

type corpusBindings map[string]corpusBinding

func (entries corpusBindings) lookup(id string) corpusBinding {
	GinkgoHelper()
	entry, found := entries[id]
	Expect(found).To(BeTrue(), "catalog has no fixture binding for %q", id)
	return entry
}

func corpusIndex(catalog, namespace string, count int) corpusBindings {
	GinkgoHelper()
	var doc struct {
		Namespace string
		Entries   []corpusBinding
	}
	Expect(json.Unmarshal([]byte(catalog), &doc)).To(Succeed())
	Expect(doc.Namespace).To(Equal(namespace))
	index := make(corpusBindings, len(doc.Entries))
	for _, entry := range doc.Entries {
		index[namespace+":"+entry.ID] = entry
	}
	Expect(index).To(HaveLen(count))
	return index
}

var _ = Describe("Factory context corpus rehearsal", func() {
	// per specs/003-task-context-and-skills.md:52
	// per specs/003-task-context-and-skills.md:188
	// per specs/003-task-context-and-skills.md:216
	It("finds the intended lesson and decision under budget and recovers the lesson after line drift", func() {
		const revision = "5af8ceffc2035b2469867d64e48d870c9f2ac0da"
		const lesson = "lessons:h-19cf29861c630f82d907aa4ae6e54854cbecf634b0c5a8476aa04e21a50b32eb"
		const decision = "decisions:h-b414f280827c1b94bcee62e62c08bc2c8f668f60c08e92911711adc778ebd535"
		const lessonPath = "memory/lessons/001-verification-contract.md"
		const logPath = "docs/DECISION_LOG.md"
		bin, repo := fixtureDirectories()
		imageGit("..", "clone", "--quiet", "--local", "--shared", "--no-checkout", "--", ".", repo)
		imageGit(repo, "-c", "core.autocrlf=false", "checkout", "--quiet", "--detach", revision)
		Expect(strings.TrimSpace(imageGit(repo, "rev-parse", "HEAD"))).To(Equal(revision))
		binary := filepath.Join(bin, "factory")
		writeFixture(binary, candidateBinary, 0700)
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GORACE": "atexit_sleep_ms=0"}
		cli := func(args ...string) cliResult { return handoffNativeExactProcess(repo, env, "", binary, args...) }
		generate := func(namespace, level string, paths ...string) string {
			GinkgoHelper()
			args := []string{"context", "catalog", "markdown", "--namespace", namespace, "--level", level, "--"}
			result := cli(append(args, paths...)...)
			Expect(result.status).To(BeZero(), "%s", result.stderr)
			Expect(result.stderr).To(BeEmpty())
			return result.stdout
		}
		paths, err := fs.Glob(os.DirFS(repo), "memory/lessons/*.md")
		Expect(err).NotTo(HaveOccurred())
		Expect(paths).To(HaveLen(188))
		lessons := generate("lessons", "1", paths...)
		slices.Reverse(paths)
		Expect(generate("lessons", "1", paths...)).To(Equal(lessons))
		writeContextFixture(repo, "lessons.json", lessons)
		decisions := generate("decisions", "2", logPath)
		Expect(generate("decisions", "2", logPath)).To(Equal(decisions))
		writeContextFixture(repo, "decisions.json", decisions)
		index := corpusIndex(lessons, "lessons", 188)
		maps.Copy(index, corpusIndex(decisions, "decisions", 192))
		validate := func() cliResult {
			return cli("context", "validate", "--catalog", "lessons.json", "--catalog", "decisions.json")
		}
		valid := cliResult{"Validated 2 catalog(s), 380 source binding(s).\n", "", 0}
		Expect(validate()).To(Equal(valid))
		preview := func(selection string) cliResult {
			writeContextFixture(repo, "task.json", `{"version":1,"catalogs":["lessons.json","decisions.json"],"max_bytes":4096,`+selection+"}")
			return cli("context", "preview", "--request", "task.json", "--json")
		}
		search := func(query string) fileContextEnvelope {
			return fileContextJSON(preview(fmt.Sprintf(`"search":{"query":%q}`, query)))
		}
		lessonSource := trackerFile(repo, lessonPath)
		// per docs/DECISION_LOG.md:9462
		for _, q := range []struct {
			query, id, path, source string
			first, last, bytes      int
			included, omitted       []string
		}{
			{"Verification Contract", lesson, lessonPath, lessonSource, 1, 29, 3754,
				[]string{"Lesson 001", "Lesson 037"},
				[]string{"Decision 110", "Decision 53", "Decision 47", "Decision 183", "Lesson 007", "Lesson 034", "Lesson 115"}},
			{"bounded repair loops", decision, logPath, trackerFile(repo, logPath), 1712, 1762, 3578,
				[]string{"Decision 47"},
				[]string{"Decision 75", "Decision 103", "Decision 74", "Decision 99", "Decision 66", "Decision 65", "Lesson 007", "Lesson 032"}},
		} {
			p := search(q.query)
			excerpt := expectCorpusPassage(p, q.id, q.path, q.source, q.first, q.last)
			Expect(index.lookup(q.id).Pin).To(Equal(fmt.Sprintf("%x", sha256.Sum256([]byte(excerpt)))))
			Expect(p.Included[0].Rank).To(Equal(1))
			Expect(p.Included[0].Reason).To(Equal("search"))
			Expect(p.PayloadBytes).To(Equal(q.bytes))
			var included, omitted []string
			items := searchItems(p).Items
			Expect(p.Included).To(HaveLen(len(items)))
			for i, item := range items {
				Expect(item.Citations).To(HaveLen(1))
				id := item.Citations[0].ID
				Expect(p.Included[i].Citations).To(HaveLen(1))
				var citation struct{ ID string }
				Expect(json.Unmarshal(p.Included[i].Citations[0], &citation)).To(Succeed())
				Expect(citation.ID).To(Equal(id))
				included = append(included, index.lookup(id).label())
			}
			Expect(included).To(Equal(q.included))
			for id, reason := range searchOmissions(p) {
				Expect(reason).To(Equal("byte_limit"))
				omitted = append(omitted, index.lookup(id).label())
			}
			Expect(omitted).To(ConsistOf(q.omitted))
		}

		const required = `"select":[{"source":"` + lesson + `"}]`
		before := fileContextJSON(preview(required))
		original := expectCorpusPassage(before, lesson, lessonPath, lessonSource, 1, 29)
		moved := "\n" + lessonSource
		writeContextFixture(repo, lessonPath, moved)
		for _, refusal := range []cliResult{validate(), preview(required)} {
			fileContextRefusal(refusal)
			Expect(refusal.stderr).To(ContainSubstring(lesson))
			Expect(refusal.stderr).To(ContainSubstring("stale range"))
		}
		stale := search("Verification Contract")
		Expect(searchOmissions(stale)).To(HaveKeyWithValue(lesson, "stale_range"))
		for _, item := range searchItems(stale).Items {
			for _, citation := range item.Citations {
				Expect(citation.ID).NotTo(Equal(lesson))
			}
		}
		regenerated := generate("lessons", "1", paths...)
		Expect(corpusIndex(regenerated, "lessons", 188).lookup(lesson).Pin).To(Equal(index.lookup(lesson).Pin))
		writeContextFixture(repo, "lessons.json", regenerated)
		Expect(validate()).To(Equal(valid))
		after := fileContextJSON(preview(required))
		Expect(expectCorpusPassage(after, lesson, lessonPath, moved, 2, 30)).To(Equal(original))
		Expect(after.Digest).NotTo(Equal(before.Digest))
		restored := search("Verification Contract")
		Expect(expectCorpusPassage(restored, lesson, lessonPath, moved, 2, 30)).To(Equal(original))
		Expect(restored.Included[0].Rank).To(Equal(1))
	})
})

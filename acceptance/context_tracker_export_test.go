package acceptance_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const trackerExample = "../examples/context/tracker-export"

type trackerRecord struct {
	Instance string                         `json:"instance"`
	ID       string                         `json:"id"`
	Type     string                         `json:"type"`
	Revision string                         `json:"revision"`
	Fields   map[string]string              `json:"fields"`
	Links    map[string][]map[string]string `json:"links,omitempty"`
}

func trackerFile(repo, name string) string {
	GinkgoHelper()
	body, err := fs.ReadFile(os.DirFS(repo), name)
	Expect(err).NotTo(HaveOccurred(), "%s", name)
	return string(body)
}

func trackerJSON(repo, name string, value any) {
	GinkgoHelper()
	body, err := json.Marshal(value)
	Expect(err).NotTo(HaveOccurred())
	writeFixture(filepath.Join(repo, name), body, 0600)
}

var _ = Describe("Offline Aha! and Jira tracker export", Ordered, ContinueOnFailure, func() {
	var bin, repo string
	var records []trackerRecord
	var run func() cliResult
	var preview func() cliResult

	BeforeAll(func() {
		bin = GinkgoT().TempDir()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		// A standalone producer must build outside the source module with no module downloads.
		source := trackerFile(trackerExample, "main.go")
		writeFixture(filepath.Join(bin, "main.go"), []byte(source), 0600)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		built := handoffNativeProcessContext(ctx, bin, map[string]string{"GO111MODULE": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off"}, false, "", "go", "build", "-o", "exporter", "main.go")
		Expect(built.status).To(BeZero(), "%s", built.stderr)
	})

	BeforeEach(func() {
		repo = GinkgoT().TempDir()
		imageGit(repo, "init", "--quiet")
		snapshot := trackerFile(trackerExample, "snapshot.json")
		records = nil
		Expect(json.Unmarshal([]byte(snapshot), &records)).To(Succeed())
		writeContextFixture(repo, "snapshot.json", snapshot)
		writeContextFixture(repo, "profile.json", trackerFile(trackerExample, "aha-jira-epic.json"))
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull, "GORACE": "atexit_sleep_ms=0"}
		run = func() cliResult {
			return handoffNativeExactProcess(repo, env, "", filepath.Join(bin, "exporter"), "profile.json", "snapshot.json", "PAY-142")
		}
		preview = func() cliResult {
			return handoffNativeExactProcess(repo, env, "", filepath.Join(bin, "factory"), "context", "preview", "--request", "exports/request.json", "--json")
		}
	})

	// per specs/003-task-context-and-skills.md:270
	// per specs/003-task-context-and-skills.md:278
	// per specs/003-task-context-and-skills.md:296
	// per docs/DECISION_LOG.md:9428
	It("publishes only the four linked, pinned records and previews their upstream revisions in order", func() {
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		itemDir := os.DirFS(repo)
		for _, file := range []string{"request", "jira", "aha"} {
			kind := "catalog"
			if file == "request" {
				kind = "request"
			}
			expectProducerShape(contextSchema(kind), trackerFile(repo, "exports/"+file+".json"), true)
		}
		imageGit(repo, "add", "exports")
		raw := preview()
		p := fileContextJSON(raw)
		var body struct {
			Items []struct {
				Text      string
				Citations []struct {
					ID, Path, SHA256 string
					Origin           struct{ Ref, Revision string }
				}
			}
		}
		Expect(json.Unmarshal(p.Payload, &body)).To(Succeed())
		Expect(body.Items).To(HaveLen(4))
		want := []struct{ id, ref, revision, label, field string }{
			{"jira:PAY-142", "acme-jira:PAY-142", "jira-change-142-7", "Story", "Show the expected refund date after approval."},
			{"jira:PAY-100", "acme-jira:PAY-100", "jira-change-100-4", "Epic", "Give customers a clear refund timeline."},
			{"aha:REF-12", "acme-aha:REF-12", "aha-change-12-8", "Feature", "Show the estimated date in the customer's local time."},
			{"aha:INIT-3", "acme-aha:INIT-3", "aha-change-3-2", "Initiative", "Reduce support contacts about refund status."},
		}
		for i, spec := range want {
			item := body.Items[i]
			Expect(item.Text).To(ContainSubstring(spec.label))
			Expect(item.Text).To(ContainSubstring(spec.field))
			Expect(item.Citations).To(HaveLen(1))
			cite := item.Citations[0]
			Expect(cite.ID).To(Equal(spec.id))
			Expect(cite.Origin.Ref).To(Equal(spec.ref))
			Expect(cite.Origin.Revision).To(Equal(spec.revision))
			Expect(cite.SHA256).To(Equal(fmt.Sprintf("%x", sha256.Sum256([]byte(trackerFile(repo, cite.Path))))))
		}
		omitted := []string{"PRIVATE-NOTE-EXAMPLE", "SIGNED-URL-EXAMPLE", "REF-99", "PAY-143", "PAY-144", "PAY-145", "PAY-146", "Sibling ", "Unlinked namesake requirement."}
		checkPrivate := func(s string) {
			GinkgoHelper()
			for _, text := range omitted {
				Expect(s).NotTo(ContainSubstring(text))
			}
		}
		snapshot := trackerFile(trackerExample, "snapshot.json")
		for _, marker := range omitted {
			Expect(snapshot).To(ContainSubstring(marker), "the test snapshot must contain the excluded material")
		}
		var featureTitles []string
		for _, record := range records {
			if record.Type == "Feature" {
				featureTitles = append(featureTitles, record.Fields["title"])
			}
		}
		Expect(featureTitles).To(ConsistOf("Refund transparency", "Refund transparency"))
		checkPrivate(result.stdout + result.stderr + raw.stdout + raw.stderr)
		Expect(fs.WalkDir(itemDir, "exports", func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				checkPrivate(trackerFile(repo, path))
			}
			return err
		})).To(Succeed())

		for i, item := range body.Items {
			path := item.Citations[0].Path
			original := trackerFile(repo, path)
			lines := strings.Split(original, "\n")
			Expect(len(lines)).To(BeNumerically(">=", 2))
			Expect(lines[1]).To(Equal(want[i].field))
			lines[1] = "Tampered with this field."
			edited := strings.Join(lines, "\n")
			writeContextFixture(repo, path, edited)
			stale := preview()
			fileContextRefusal(stale)
			Expect(stale.stderr).To(ContainSubstring("stale range pin"))
			if i == 0 {
				Expect(run().status).NotTo(BeZero(), "an existing export must survive a repeated invocation")
				Expect(trackerFile(repo, path)).To(Equal(edited))
			}
			writeContextFixture(repo, path, original)
		}
	})

	// per specs/003-task-context-and-skills.md:247
	// per specs/003-task-context-and-skills.md:258
	It("takes the assigned ticket's native type and field from the team's mapping", func() {
		var profile []map[string]string
		Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
		profile[0]["type"], profile[0]["field"] = "Delivery Slice", "custom_criteria"
		trackerJSON(repo, "profile.json", profile)
		for i := range records {
			if records[i].ID == "PAY-142" {
				records[i].Type = "Delivery Slice"
				records[i].Fields["custom_criteria"] = "Only the configured field belongs here."
			}
		}
		trackerJSON(repo, "snapshot.json", records)
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		imageGit(repo, "add", "exports")
		raw := fileContextJSON(preview())
		Expect(string(raw.Payload)).To(ContainSubstring("Delivery Slice"))
		Expect(string(raw.Payload)).To(ContainSubstring("Only the configured field belongs here."))
		Expect(string(raw.Payload)).NotTo(ContainSubstring("Show the expected refund date after approval."))
	})

	// per specs/003-task-context-and-skills.md:251
	// per specs/003-task-context-and-skills.md:288
	It("refuses missing, dangling, and ambiguous counterpart links without publishing a request", func() {
		byID := make(map[string]*trackerRecord)
		for i := range records {
			byID[records[i].ID] = &records[i]
		}
		epic := byID["PAY-100"]
		Expect(epic).NotTo(BeNil())
		link := epic.Links["counterpart"]
		refusal := func(diagnostic string) {
			GinkgoHelper()
			r := run()
			Expect(r.status).NotTo(BeZero())
			Expect(r.stderr).To(ContainSubstring(diagnostic))
			Expect(r.stdout + r.stderr).NotTo(ContainSubstring("PRIVATE-NOTE-EXAMPLE"))
			Expect(r.stdout + r.stderr).NotTo(ContainSubstring("SIGNED-URL-EXAMPLE"))
			_, err := os.Stat(filepath.Join(repo, "exports", "request.json"))
			Expect(os.IsNotExist(err)).To(BeTrue())
		}
		const counterpartCount = `acme-jira:PAY-100 expected one "counterpart" link to acme-aha, found `
		for _, tc := range []struct {
			targets    []map[string]string
			diagnostic string
		}{
			{nil, counterpartCount + "0"},
			{[]map[string]string{{"instance": "acme-aha", "id": "ABSENT"}}, "acme-aha:ABSENT missing"},
			{[]map[string]string{{"instance": "another-aha", "id": "REF-12"}}, `acme-jira:PAY-100 needs a valid "counterpart" link to instance acme-aha`},
			{[]map[string]string{{"instance": "acme-aha", "id": "REF-12"}, {"instance": "acme-aha", "id": "REF-99"}}, counterpartCount + "2"},
		} {
			if len(tc.targets) == 0 {
				delete(epic.Links, "counterpart")
			} else {
				epic.Links["counterpart"] = tc.targets
			}
			trackerJSON(repo, "snapshot.json", records)
			refusal(tc.diagnostic)
		}

		epic.Links["counterpart"] = link
		Expect(byID["REF-12"]).NotTo(BeNil())
		trackerJSON(repo, "snapshot.json", append(records, *byID["REF-12"]))
		refusal("duplicate snapshot identity acme-aha:REF-12")

		Expect(byID["REF-99"]).NotTo(BeNil())
		trackerJSON(repo, "snapshot.json", append(records, *byID["REF-99"]))
		r := run()
		Expect(r.status).To(BeZero(), "a duplicate outside the selected chain: %s", r.stderr)
	})
})

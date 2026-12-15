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
	TypeID   string                         `json:"type_id,omitempty"`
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

func buildTrackerExporter(bin string) {
	GinkgoHelper()
	// A standalone producer must build outside the source module with no module downloads.
	source := trackerFile(trackerExample, "main.go")
	writeFixture(filepath.Join(bin, "main.go"), []byte(source), 0600)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	built := handoffNativeProcessContext(ctx, bin, map[string]string{"GO111MODULE": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off"}, false, "", "go", "build", "-o", "exporter", "main.go")
	Expect(built.status).To(BeZero(), "%s", built.stderr)
}

var _ = Describe("Offline tracker export", Ordered, ContinueOnFailure, func() {
	var bin, repo, ticket string
	var records []trackerRecord
	var run func() cliResult
	var preview func() cliResult

	BeforeAll(func() {
		bin = GinkgoT().TempDir()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		buildTrackerExporter(bin)
	})

	loadExample := func(profileName, snapshotName string) {
		GinkgoHelper()
		snapshot := trackerFile(trackerExample, snapshotName)
		records = nil
		Expect(json.Unmarshal([]byte(snapshot), &records)).To(Succeed())
		writeContextFixture(repo, "snapshot.json", snapshot)
		writeContextFixture(repo, "profile.json", trackerFile(trackerExample, profileName))
	}
	BeforeEach(func() {
		ticket = "PAY-142"
		repo = GinkgoT().TempDir()
		imageGit(repo, "init", "--quiet")
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull, "GORACE": "atexit_sleep_ms=0"}
		run = func() cliResult {
			return handoffNativeExactProcess(repo, env, "", filepath.Join(bin, "exporter"), "profile.json", "snapshot.json", ticket)
		}
		preview = func() cliResult {
			return handoffNativeExactProcess(repo, env, "", filepath.Join(bin, "factory"), "context", "preview", "--request", "exports/request.json", "--json")
		}
	})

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

	type expectedItem struct{ id, ref, revision, label, field string }
	expectPublished := func(want []expectedItem, catalogNames, omitted []string) {
		GinkgoHelper()
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		itemDir := os.DirFS(repo)
		for _, file := range append([]string{"request"}, catalogNames...) {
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
		Expect(body.Items).To(HaveLen(len(want)))
		for i, spec := range want {
			item := body.Items[i]
			_, id, ok := strings.Cut(spec.id, ":")
			Expect(ok).To(BeTrue())
			Expect(item.Text).To(Equal(spec.label + " " + id + "\n" + spec.field + "\n"))
			Expect(item.Citations).To(HaveLen(1))
			cite := item.Citations[0]
			Expect(cite.ID).To(Equal(spec.id))
			Expect(cite.Origin.Ref).To(Equal(spec.ref))
			Expect(cite.Origin.Revision).To(Equal(spec.revision))
			Expect(cite.SHA256).To(Equal(fmt.Sprintf("%x", sha256.Sum256([]byte(trackerFile(repo, cite.Path))))))
		}
		checkPrivate := func(s string) {
			GinkgoHelper()
			for _, text := range omitted {
				Expect(s).NotTo(ContainSubstring(text))
			}
		}
		snapshot := trackerFile(repo, "snapshot.json")
		for _, marker := range omitted {
			Expect(snapshot).To(ContainSubstring(marker), "the test snapshot must contain the excluded material")
		}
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
	}
	jiraOmissions := []string{"PRIVATE-NOTE-EXAMPLE", "SIGNED-URL-EXAMPLE", "REF-99", "PAY-143", "PAY-144", "PAY-145", "PAY-146", "Sibling ", "Unlinked namesake requirement."}
	// per specs/003-task-context-and-skills.md:270
	// per specs/003-task-context-and-skills.md:278
	// per specs/003-task-context-and-skills.md:284
	// per specs/003-task-context-and-skills.md:296
	// per docs/DECISION_LOG.md:9428
	DescribeTable("publishes the ordered Jira and Aha! records with pinned upstream citations", func(profileName, snapshotName string, want []expectedItem) {
		loadExample(profileName, snapshotName)
		var featureTitles []string
		for _, record := range records {
			if record.Type == "Feature" {
				featureTitles = append(featureTitles, record.Fields["title"])
			}
		}
		Expect(featureTitles).To(ConsistOf("Refund transparency", "Refund transparency"))
		expectPublished(want, []string{"jira", "aha"}, jiraOmissions)
	},
		Entry("Feature mapped to the parent Epic", "aha-jira-epic.json", "snapshot.json", []expectedItem{
			{"jira:PAY-142", "acme-jira:PAY-142", "jira-change-142-7", "Story", "Show the expected refund date after approval."},
			{"jira:PAY-100", "acme-jira:PAY-100", "jira-change-100-4", "Epic", "Give customers a clear refund timeline."},
			{"aha:REF-12", "acme-aha:REF-12", "aha-change-12-8", "Feature", "Show the estimated date in the customer's local time."},
			{"aha:INIT-3", "acme-aha:INIT-3", "aha-change-3-2", "Initiative", "Reduce support contacts about refund status."},
		}),
		Entry("Feature mapped directly to the assigned story", "aha-jira-story.json", "story-snapshot.json", []expectedItem{
			{"jira:PAY-142", "acme-jira:PAY-142", "jira-change-142-9", "Delivery Slice", "Show the expected refund date after approval."},
			{"aha:REF-12", "acme-aha:REF-12", "aha-change-12-9", "Feature", "Show the estimated date in the customer's local time."},
			{"jira:PAY-100", "acme-jira:PAY-100", "jira-change-100-5", "Epic", "Give customers a clear refund timeline."},
			{"aha:MF-7", "acme-aha:MF-7", "aha-change-7-3", "Master Feature", "Make refund progress visible from approval to settlement."},
		}),
	)

	// per specs/003-task-context-and-skills.md:247
	// per specs/003-task-context-and-skills.md:258
	It("takes the assigned ticket's native type and field from the team's mapping", func() {
		loadExample("aha-jira-epic.json", "snapshot.json")
		var profile []map[string]string
		Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
		profile[0]["type"], profile[0]["field"] = "Delivery Slice", "custom_criteria"
		trackerJSON(repo, "profile.json", profile)
		for i := range records {
			if records[i].ID == "PAY-142" {
				records[i].Type = "Delivery Slice "
				records[i].Fields["custom_criteria"] = "Only the configured field belongs here."
			}
		}
		trackerJSON(repo, "snapshot.json", records)
		refusal("does not match type selector")
		profile[0]["type"] = "Delivery Slice "
		trackerJSON(repo, "profile.json", profile)
		result := run()
		Expect(result.status).To(BeZero(), "%s", result.stderr)
		imageGit(repo, "add", "exports")
		raw := fileContextJSON(preview())
		Expect(string(raw.Payload)).To(ContainSubstring("Delivery Slice  PAY-142"))
		Expect(string(raw.Payload)).To(ContainSubstring("Only the configured field belongs here."))
		Expect(string(raw.Payload)).NotTo(ContainSubstring("Show the expected refund date after approval."))
	})

	// per specs/003-task-context-and-skills.md:251
	// per specs/003-task-context-and-skills.md:288
	It("refuses missing, dangling, and ambiguous counterpart links without publishing a request", func() {
		loadExample("aha-jira-epic.json", "snapshot.json")
		byID := make(map[string]*trackerRecord)
		for i := range records {
			byID[records[i].ID] = &records[i]
		}
		epic := byID["PAY-100"]
		Expect(epic).NotTo(BeNil())
		link := epic.Links["counterpart"]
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

	recordByID := func(instance, id string) *trackerRecord {
		GinkgoHelper()
		for i := range records {
			if records[i].ID == id && records[i].Instance == instance {
				return &records[i]
			}
		}
		Fail("missing fixture record: " + instance + ":" + id)
		return nil
	}
	// per specs/003-task-context-and-skills.md:259
	It("matches a custom Jira type by stable identifier and publishes its current label", func() {
		loadExample("aha-jira-story.json", "story-snapshot.json")
		var profile []map[string]any
		Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
		Expect(profile).To(HaveLen(4))
		profile[0]["type"] = "Delivery Slice"
		trackerJSON(repo, "profile.json", profile)
		refusal("invalid mapping at step 1")
		delete(profile[0], "type")
		trackerJSON(repo, "profile.json", profile)

		assigned := recordByID("acme-jira", ticket)
		Expect(assigned.TypeID).To(Equal("10042"))
		assigned.TypeID = "10043"
		trackerJSON(repo, "snapshot.json", records)
		refusal("does not match type selector")

		assigned.TypeID = "10042"
		assigned.Type = ""
		trackerJSON(repo, "snapshot.json", records)
		refusal("missing native type label")

		assigned.Type = "Delivery Increment"
		trackerJSON(repo, "snapshot.json", records)
		out := run()
		Expect(out.status).To(BeZero(), "%s", out.stderr)
		imageGit(repo, "add", "exports")
		payload := string(fileContextJSON(preview()).Payload)
		Expect(payload).To(ContainSubstring("Delivery Increment PAY-142"))
		Expect(payload).NotTo(ContainSubstring("Delivery Slice"))
	})

	// per specs/003-task-context-and-skills.md:252
	// per specs/003-task-context-and-skills.md:289
	It("rejects invalid branch origins and never guesses a missing or ambiguous story counterpart", func() {
		loadExample("aha-jira-story.json", "story-snapshot.json")
		var profile []map[string]any
		Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
		Expect(profile).To(HaveLen(4))
		for _, n := range []int{-1, 0, 3, 4} {
			profile[2]["from_step"] = n
			trackerJSON(repo, "profile.json", profile)
			refusal("mapping step 3: from_step must identify an earlier step")
		}
		profile[2]["from_step"] = 2
		trackerJSON(repo, "profile.json", profile)
		refusal(`acme-aha:REF-12 expected one "parent" link`)

		loadExample("aha-jira-story.json", "story-snapshot.json")
		assigned := recordByID("acme-jira", ticket)
		target := assigned.Links["counterpart"]
		Expect(target).To(HaveLen(1))
		delete(assigned.Links, "counterpart")
		trackerJSON(repo, "snapshot.json", records)
		refusal(`acme-jira:PAY-142 expected one "counterpart" link`)
		assigned.Links["counterpart"] = append(target, map[string]string{"instance": "acme-aha", "id": "REF-99"})
		trackerJSON(repo, "snapshot.json", records)
		refusal(`acme-jira:PAY-142 expected one "counterpart" link`)
	})
	// per specs/003-task-context-and-skills.md:250
	// per specs/003-task-context-and-skills.md:284
	It("refuses a link back to an already selected upstream record under a different namespace", func() {
		loadExample("aha-jira-story.json", "story-snapshot.json")
		var profile []map[string]any
		Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
		Expect(profile).To(HaveLen(4))
		profile = append(profile[:2], map[string]any{
			"instance": "acme-jira", "namespace": "jira-alias", "type_id": "10042", "field": "custom_criteria", "via": "assigned",
		})
		trackerJSON(repo, "profile.json", profile)
		for i := range records {
			if records[i].Instance == "acme-aha" && records[i].ID == "REF-12" {
				records[i].Links = map[string][]map[string]string{"assigned": {{"instance": "acme-jira", "id": "PAY-142"}}}
			}
		}
		trackerJSON(repo, "snapshot.json", records)
		refusal("repeated snapshot identity acme-jira:PAY-142")
	})

	Context("Linear", func() {
		issue := expectedItem{"linear:ENG-8", "acme-linear:ENG-8", "issue-8-r4", "Issue", "Show the expected refund date after approval."}
		project := expectedItem{"linear:PROJECT-2", "acme-linear:PROJECT-2", "project-2-r3", "Project", "Give customers a clear refund timeline."}
		initiative := expectedItem{"linear:INIT-5", "acme-linear:INIT-5", "initiative-5-r2", "Initiative", "Reduce refund status inquiries."}
		other := expectedItem{"linear:ENG-9", "acme-linear:ENG-9", "issue-9-r1", "Issue", "Show a receipt for an approved refund."}
		published := func(want []expectedItem, excluded ...string) {
			GinkgoHelper()
			expectPublished(want, []string{"linear"}, append([]string{"PRIVATE-NOTE-EXAMPLE", "SIGNED-URL-EXAMPLE"}, excluded...))
		}
		profileSteps := func() []map[string]any {
			GinkgoHelper()
			var profile []map[string]any
			Expect(json.Unmarshal([]byte(trackerFile(repo, "profile.json")), &profile)).To(Succeed())
			Expect(profile).To(HaveLen(3))
			return profile
		}
		BeforeEach(func() {
			ticket = "ENG-8"
			loadExample("linear.json", "linear-snapshot.json")
		})

		// per specs/003-task-context-and-skills.md:285
		// per specs/003-task-context-and-skills.md:292
		It("exports the linked Issue, Project and Initiative, with separate preview refusals for a missing ID and a short budget", func() {
			published([]expectedItem{issue, project, initiative}, "ENG-9")
			const path = "exports/request.json"
			var request map[string]any
			Expect(json.Unmarshal([]byte(trackerFile(repo, path)), &request)).To(Succeed())
			payloadBytes := fileContextJSON(preview()).PayloadBytes
			request["max_bytes"] = payloadBytes - 1
			trackerJSON(repo, path, request)
			short := preview()
			fileContextRefusal(short)
			Expect(short.stderr).To(ContainSubstring("required payload needs %d bytes, limit %d", payloadBytes, payloadBytes-1))
			delete(request, "max_bytes")
			request["select"] = []map[string]string{{"source": "linear:ABSENT"}}
			trackerJSON(repo, path, request)
			missing := preview()
			fileContextRefusal(missing)
			Expect(missing.stderr).To(ContainSubstring("linear:ABSENT"))
		})

		// per specs/003-task-context-and-skills.md:260
		// per specs/003-task-context-and-skills.md:286
		DescribeTable("previews only the linked portion of the assigned Issue's context", func(assigned, source, link string, want []expectedItem, excluded []string) {
			ticket = assigned
			if source != "" {
				r := recordByID("acme-linear", source)
				Expect(r.Links).To(HaveKey(link))
				delete(r.Links, link)
				trackerJSON(repo, "snapshot.json", records)
			}
			published(want, excluded...)
		},
			Entry("removed Project link", "ENG-8", "ENG-8", "project", []expectedItem{issue}, []string{"ENG-9", "PROJECT-2", "INIT-5"}),
			Entry("Project without an Initiative", "ENG-8", "PROJECT-2", "initiative", []expectedItem{issue, project}, []string{"ENG-9", "INIT-5"}),
			Entry("standalone ticket", "ENG-9", "", "", []expectedItem{other}, []string{"ENG-8", "PROJECT-2", "INIT-5"}),
		)

		// per specs/003-task-context-and-skills.md:260
		// per specs/003-task-context-and-skills.md:288
		It("skips descendants of an empty link while preserving an independent parent-Issue selection", func() {
			r := recordByID("acme-linear", ticket)
			r.Links["project"] = []map[string]string{}
			r.Links["parent"] = []map[string]string{{"instance": "acme-linear", "id": "ENG-9"}}
			recordByID("acme-linear", "ENG-9").Links = map[string][]map[string]string{"initiative": {{"instance": "acme-linear", "id": "INIT-5"}}}
			trackerJSON(repo, "snapshot.json", records)
			profile := profileSteps()
			delete(profile[2], "optional") // Required only when its source Project exists.
			parent := map[string]any{"instance": "acme-linear", "namespace": "linear", "type": "Issue", "field": "acceptance", "from_step": 1, "via": "parent"}
			parentObjective := map[string]any{"instance": "acme-linear", "namespace": "linear", "type": "Initiative", "field": "objective", "from_step": 4, "via": "initiative"}
			trackerJSON(repo, "profile.json", append(profile, parent, parentObjective))
			published([]expectedItem{issue, other, initiative}, "PROJECT-2")
		})

		// per specs/003-task-context-and-skills.md:249
		// per specs/003-task-context-and-skills.md:289
		It("rejects present invalid optional links and an absent required link on a selected Project", func() {
			r := recordByID("acme-linear", ticket)
			original := r.Links["project"]
			for _, tc := range []struct {
				targets    []map[string]string
				diagnostic string
			}{
				{nil, `acme-linear:ENG-8 link "project" must be an array`},
				{[]map[string]string{{"instance": "acme-linear", "id": "ABSENT"}}, "acme-linear:ABSENT"},
				{[]map[string]string{{"instance": "another-linear", "id": "PROJECT-2"}}, `acme-linear:ENG-8 needs a valid "project" link to instance acme-linear`},
				{append(append([]map[string]string{}, original...), map[string]string{"instance": "acme-linear", "id": "PROJECT-3"}), "found 2"},
			} {
				r.Links["project"] = tc.targets
				trackerJSON(repo, "snapshot.json", records)
				refusal(tc.diagnostic)
			}
			r.Links["project"] = original
			projectLinks := recordByID("acme-linear", "PROJECT-2").Links
			delete(projectLinks, "initiative")
			trackerJSON(repo, "snapshot.json", records)
			profile := profileSteps()
			delete(profile[2], "optional")
			trackerJSON(repo, "profile.json", profile)
			refusal(`acme-linear:PROJECT-2 expected one "initiative" link to acme-linear, found 0`)
			projectLinks["initiative"] = nil
			trackerJSON(repo, "snapshot.json", records)
			refusal(`acme-linear:PROJECT-2 link "initiative" must be an array`)
		})

		// per specs/003-task-context-and-skills.md:252
		// per specs/003-task-context-and-skills.md:288
		It("validates the assignment and mapping even when the branch would otherwise be skipped", func() {
			profile := profileSteps()
			profile[0]["optional"] = true
			trackerJSON(repo, "profile.json", profile)
			refusal("step 1")
			delete(profile[0], "optional")
			ticket = "ENG-9"
			profile[2]["from_step"] = 3
			trackerJSON(repo, "profile.json", profile)
			refusal("step 3")
		})
	})
})

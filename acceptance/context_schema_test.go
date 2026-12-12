package acceptance_test

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const contextSchemaRoot = "schemas/context/v1"

func readSchemaDocument(name string) any {
	GinkgoHelper()
	data, err := fs.ReadFile(os.DirFS(".."), name)
	Expect(err).NotTo(HaveOccurred(), "%s", name)
	Expect(jsontext.Value(data).IsValid()).To(BeTrue(), "invalid or duplicate JSON members in %s", name)
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	Expect(err).NotTo(HaveOccurred(), "%s", name)
	return doc
}

func contextSchema(kind string) *jsonschema.Schema {
	GinkgoHelper()
	name := kind + ".schema.json"
	doc := readSchemaDocument(path.Join(contextSchemaRoot, name))
	Expect(doc).To(HaveKeyWithValue("$schema", "https://json-schema.org/draft/2020-12/schema"))
	c := jsonschema.NewCompiler()
	c.UseLoader(jsonschema.SchemeURLLoader{}) // Only this resource and embedded metaschemas are available.
	uri := "https://example.invalid/" + name
	Expect(c.AddResource(uri, doc)).To(Succeed())
	schema, err := c.Compile(uri)
	Expect(err).NotTo(HaveOccurred())
	return schema
}

func expectProducerShape(schema *jsonschema.Schema, document string, accepts bool) {
	GinkgoHelper()
	input, err := jsonschema.UnmarshalJSON(strings.NewReader(document))
	Expect(err).NotTo(HaveOccurred(), "malformed test fixture")
	err = schema.Validate(input)
	if accepts {
		Expect(err).NotTo(HaveOccurred())
	} else {
		Expect(err).To(HaveOccurred(), "schema accepted %.200s", document)
	}
}

var _ = Describe("Portable context producer schemas", func() {
	// per specs/003-task-context-and-skills.md:346
	// per specs/003-task-context-and-skills.md:350
	It("checks every published producer example offline against the declared draft", func() {
		schemas := map[string]*jsonschema.Schema{"request": contextSchema("request"), "catalog": contextSchema("catalog")}
		for _, group := range []string{"valid", "invalid"} {
			seen := map[string]bool{}
			dir := path.Join(contextSchemaRoot, "examples", group)
			err := fs.WalkDir(os.DirFS(".."), dir, func(name string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				kind, _, _ := strings.Cut(entry.Name(), "-")
				Expect(schemas).To(HaveKey(kind), "%s", name)
				Expect(path.Ext(name)).To(Equal(".json"))
				err = schemas[kind].Validate(readSchemaDocument(name))
				if group == "valid" {
					Expect(err).NotTo(HaveOccurred(), "%s", name)
				} else {
					Expect(err).To(HaveOccurred(), "unexpectedly accepted %s", name)
				}
				seen[kind] = true
				return nil
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(seen).To(HaveLen(2), "need catalog and request examples in %s", dir)
		}
	})

	// per specs/003-task-context-and-skills.md:96
	// per specs/003-task-context-and-skills.md:120
	// per specs/003-task-context-and-skills.md:239
	// per specs/003-task-context-and-skills.md:465
	It("admits each request variant while rejecting mixed selectors, misspelled fields and excessive limits", func() {
		s := contextSchema("request")
		for _, fields := range []string{
			`"select":[{"file":"guide.md","lines":[1,1]}],"max_bytes":1`,
			`"select":[{"file":"./.gitignore"},{"file":"notes/.factory-guide"}]`,
			`"select":[{"source":"svc:rule","use_summary":true},{"skill":"svc:check"}],"role":"reviewer","max_bytes":1048576`,
			`"select":[],"search":{"query":"返金","scope":"services/payments"}`, `"search":{"query":"refund"}`,
		} {
			expectProducerShape(s, `{"version":1,`+fields+"}", true)
		}
		for _, fields := range []string{
			`"select":[]`, `"unknown":true,"select":[{"file":"a"}]`, `"search":{"query":"a","unk":true}`,
			`"select":[{"source":"svc:one","file":"a"}]`, `"select":[{"skill":"svc:run","lines":[1,2]}]`,
			`"select":[{"file":"a","use_summary":false}]`, `"select":[{"source":"unqualified"}]`,
			`"select":[{"file":"a","lines":[0,1]}]`, `"select":[{"file":"a","lines":[1,2,3]}]`,
			`"select":[{"file":"a","lines":[1,9007199254740992]}]`, `"role":"guest","search":{"query":"q"}`,
			`"select":[{"file":"notes/../a"}]`, `"select":[{"file":".GiT/config"}]`, `"catalogs":[".FACTORY/export.json"],"search":{"query":"q"}`,
			`"select":[{"file":"/absolute"}]`, `"select":[{"file":"dir/."}]`, `"select":[{"file":"bad\u0000path"}]`,
			`"max_bytes":0,"search":{"query":"q"}`, `"max_bytes":1048577,"search":{"query":"q"}`,
		} {
			expectProducerShape(s, `{"version":1,`+fields+"}", false)
		}
		selections, catalogs := make([]string, 129), make([]string, 129)
		for i := range selections {
			selections[i] = fmt.Sprintf(`{"file":"docs/%d"}`, i)
			catalogs[i] = fmt.Sprintf(`"team/%d.json"`, i)
		}
		for _, n := range []int{128, 129} {
			expectProducerShape(s, `{"version":1,"select":[`+strings.Join(selections[:n], ",")+"]}", n == 128)
			expectProducerShape(s, `{"version":1,"search":{"query":"q"},"catalogs":[`+strings.Join(catalogs[:n], ",")+"]}", n == 128)
		}
	})

	// per specs/003-task-context-and-skills.md:177
	// per specs/003-task-context-and-skills.md:187
	// per specs/003-task-context-and-skills.md:193
	It("checks catalog variants, deferred summary bindings and independent producer size limits", func() {
		s := contextSchema("catalog")
		const source = `{"id":"one","kind":"source","description":"Source","path":"a"`
		const skill = `{"id":"run","kind":"skill","description":"Skill","path":"a"`
		pin := `,"range_sha256":"` + strings.Repeat("f", 64) + `"`
		summary := `,"summary":{"path":"summary.md","for":{"id":"team:one","path":"a","lines":null,"origin":null,"sha256":"` + strings.Repeat("e", 64) + `"}}`
		for _, entry := range []string{
			source + summary + "}", source + `,"lines":[1,9007199254740991]` + pin + "}",
			skill + `,"roles":["reviewer","wiki-maintainer"]}`,
		} {
			expectProducerShape(s, skillCatalog("team", entry), true)
		}
		for _, entry := range []string{
			source + `,"roles":["reviewer"]}`, skill + `,"roles":[]}`, skill + `,"roles":["reviewer","reviewer"]}`,
			source + pin + "}", skill + `,"lines":[1,2]` + pin + "}", source + `,"lines":[1,2],"range_sha256":"BAD"}`,
			skill + summary + "}", source + strings.Replace(summary, `,"origin":null`, "", 1) + "}",
			source + strings.Replace(summary, `"lines":null`, `"lines":[1,9007199254740992]`, 1) + "}",
			source + `,"origin":{"ref":"tool:one","revision":""}}`, source + `,"extra":1}`,
		} {
			expectProducerShape(s, skillCatalog("team", entry), false)
		}
		entries := make([]string, 1025)
		for i := range entries {
			entries[i] = fmt.Sprintf(`{"id":"s%d","kind":"source","description":"Rule","path":"a"}`, i)
		}
		expectProducerShape(s, skillCatalog("team", entries[:1024]...), true)
		expectProducerShape(s, skillCatalog("team", entries...), false)
	})

	// per specs/003-task-context-and-skills.md:195
	// per specs/003-task-context-and-skills.md:350
	It("previews the published pair in a clean worktree and leaves role, file and namespace admission to the CLI", func() {
		bin, repo := fixtureDirectories()
		writeFixture(filepath.Join(bin, "factory"), candidateBinary, 0700)
		imageGit(repo, "init", "--quiet")
		examples := path.Join(contextSchemaRoot, "examples")
		files, err := fs.Sub(os.DirFS(".."), examples)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.CopyFS(filepath.Join(repo, examples), files)).To(Succeed())
		imageGit(repo, "add", examples)
		env := map[string]string{"PATH": os.Getenv("PATH"), "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1", "GORACE": "atexit_sleep_ms=0"}
		cli := func(args ...string) cliResult {
			return handoffNativeExactProcess(repo, env, "", filepath.Join(bin, "factory"), append([]string{"context"}, args...)...)
		}
		s := contextSchema("request")
		catalog := path.Join(examples, "valid", "catalog-payments.json")
		request := path.Join(examples, "valid", "request-review.json")
		check := cli("validate", "--catalog", catalog)
		Expect(check.status).To(BeZero(), "%s", check.stderr)
		p := fileContextJSON(cli("preview", "--request", request, "--json"))
		var body struct {
			Items []struct{ Kind, Text string }
		}
		Expect(json.Unmarshal(p.Payload, &body)).To(Succeed())
		Expect(body.Items).To(HaveLen(2))
		Expect(p.Included).To(HaveLen(2))
		for i, kind := range []string{"source", "skill"} {
			Expect(body.Items[i].Kind).To(Equal(kind))
			Expect(body.Items[i].Text).NotTo(BeEmpty())
		}
		Expect(p.Included[0].Citations).To(HaveLen(1))
		Expect(string(p.Included[0].Citations[0])).To(ContainSubstring(`"id":"payments:approval"`))
		Expect(p.Included[1].Citations).To(HaveLen(1))
		Expect(string(p.Included[1].Citations[0])).To(ContainSubstring(`"id":"payments:review"`))
		search := fileContextJSON(cli("preview", "--request", path.Join(examples, "valid", "request-search.json"), "--json"))
		Expect(search.Included).To(HaveLen(1))
		Expect(search.Included[0].Reason).To(Equal("search"))
		Expect(search.Included[0].Citations).To(Equal(p.Included[0].Citations))
		fileContextRefusal(cli("validate", "--catalog", path.Join(examples, "invalid", "catalog-pin-without-lines.json")))
		fileContextRefusal(cli("preview", "--request", path.Join(examples, "invalid", "request-mixed-selector.json"), "--json"))

		catalogJSON, err := fs.ReadFile(os.DirFS(repo), catalog)
		Expect(err).NotTo(HaveOccurred())
		writeContextFixture(repo, "same-namespace.json", string(catalogJSON))
		fileContextRefusal(cli("validate", "--catalog", catalog, "--catalog", "same-namespace.json"))

		otherRole := readSchemaDocument(request).(map[string]any)
		otherRole["role"] = "implementer"
		Expect(s.Validate(otherRole)).To(Succeed())
		raw, err := json.Marshal(otherRole)
		Expect(err).NotTo(HaveOccurred())
		writeContextFixture(repo, "other-role.json", string(raw))
		fileContextRefusal(cli("preview", "--request", "other-role.json", "--json"))

		missing := `{"version":1,"select":[{"file":"absent.md"}]}`
		expectProducerShape(s, missing, true)
		writeContextFixture(repo, "missing.json", missing)
		fileContextRefusal(cli("preview", "--request", "missing.json", "--json"))
	})
})

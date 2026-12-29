package readiness

import "slices"

// Report contains only fixed, display-safe labels. specs/006-project-readiness.md:91
type Report struct {
	Version  int       `json:"schema_version"`
	Scope    string    `json:"scope"`
	Coverage string    `json:"coverage"`
	Findings []Finding `json:"findings"`
	Actions  []Action  `json:"actions"`
}

type Finding struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Label    string `json:"label"`
	Evidence string `json:"evidence"`
	Observation
}

type Observation struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

const (
	Present = "present"
	Absent  = "absent"
	Unknown = "unknown"
)

func present() Observation              { return Observation{Present, "matching file metadata"} }
func absent() Observation               { return Observation{Absent, "no match in scope"} }
func unknown(reason string) Observation { return Observation{Unknown, reason} }

type Action struct {
	FindingIDs  []string `json:"finding_ids"`
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Guide       string   `json:"guide"`
	Impact      string   `json:"impact"`
}

func (r *Report) suggest(id, description, guide string, evidence []string) {
	impact := "No project edits, code execution or model calls are needed for this inspection."
	switch id {
	case "inspect-setup":
		impact += " Initializing or upgrading later can change shared files."
	case "inspect-clone":
		impact += " Restoring a runtime later uses the network and writes local runtime files."
	case "inspect-installation":
		impact += " Running doctor later can run project code."
	}
	r.Actions = append(r.Actions, Action{
		ID: id, Description: description, Guide: "https://softwareaifactory.sh/docs/#" + guide,
		Impact: impact, FindingIDs: evidence,
	})
}

// Preserve independent opportunities in priority order. Unknown installation
// evidence cannot establish either a clone or a local installation.
// per docs/DECISION_LOG.md:10313
func summarize(findings []Finding) Report {
	r := Report{Version: 1, Scope: "Root manifests, conventional test names, GitHub Actions workflows, Factory and project client files", Coverage: "complete", Findings: findings}
	status := make(map[string]string, len(findings))
	// Keep evidence references in the report's display order. specs/006-project-readiness.md:72
	var gaps, setup []string
	for _, f := range findings {
		if f.Category == "Factory" {
			setup = append(setup, f.ID)
		}
		status[f.ID] = f.Status
		if f.Status == Unknown {
			gaps = append(gaps, f.ID)
			r.Coverage = "partial"
		}
	}
	if r.Coverage == "partial" {
		r.suggest("inspect-gaps", "Review the unknown findings first. Check the indicated limits or paths before assuming anything is missing.", "adopt", gaps)
	}
	r.suggestSetup(status, setup)
	switch {
	case status["tests"] == Present:
		r.suggest("inspect-test", "Inspect an existing test. A matching filename cannot tell you whether it runs in CI. Find the command your team uses before adding another check.", "adopt", []string{"tests"})
	case status["github-actions"] == Present:
		r.suggest("inspect-workflow", "Inspect the workflow for an existing test command. It may use a test layout outside this search.", "adopt", []string{"github-actions"})
	case len(r.Actions) == 0:
		r.suggest("define-behavior", "No test or workflow matched this scan. Define one observable behavior. Choose an example input and its expected result before choosing a test command.", "lab", []string{"tests", "github-actions"})
	}
	return r
}

func (r *Report) suggestSetup(status map[string]string, setup []string) {
	shared := []string{status["factory-launcher"], status["factory-config"], status["factory-version"]}
	record, legacy := status["factory-record"], status["factory-legacy"]
	// A known gap among the shared files is conclusive even when a
	// different marker cannot be examined. docs/DECISION_LOG.md:10333
	missing := slices.Contains(shared, Absent)
	evidence := slices.Contains(shared, Present) || record == Present
	switch {
	case legacy == Present || (missing && evidence):
		r.suggest("inspect-setup", "Some Factory files are missing or a legacy configuration exists. Review the files with your team before initializing or upgrading.", "upgrade", setup)
	case legacy != Absent || missing || slices.Contains(shared, Unknown) || record == Unknown:
		return
	case record == Absent:
		r.suggest("inspect-clone", "Shared Factory files are present without a local installation record. If this is a clone, review the setup guide before restoring a runtime.", "clone", setup)
	default:
		r.suggest("inspect-installation", "Shared Factory files and a local installation record are present. Review the doctor guide before running project checks in a trusted checkout.", "safeguards", setup)
	}
}

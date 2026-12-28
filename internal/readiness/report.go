package readiness

// Report contains only fixed, display-safe labels. specs/006-project-readiness.md:91
type Report struct {
	Version  int
	Scope    string
	Findings []Finding
	Next     Action
}

type Finding struct {
	ID, Category, Label string
	Observation
}

type Observation struct {
	Status, Reason string
}

const (
	Present = "present"
	Absent  = "absent"
	Unknown = "unknown"
)

func present() Observation              { return Observation{Status: Present} }
func absent() Observation               { return Observation{Status: Absent} }
func unknown(reason string) Observation { return Observation{Unknown, reason} }

type Action struct {
	ID, Description, Guide string
}

func summarize(findings []Finding) Report {
	r := Report{Version: 1, Scope: "Root manifests, conventional test names and GitHub Actions workflow files", Findings: findings}
	r.Next = Action{"define-behavior", "Define one observable behavior. Write down an example input and the result you expect before choosing a test command.", "#lab"}
	for _, f := range findings {
		if f.Status == Unknown {
			r.Next = Action{"inspect-gaps", "Review the unknown findings first. Check the indicated limits or paths before assuming anything is missing.", "#adopt"}
			return r
		}
		if f.Status != Present {
			continue
		}
		switch f.ID {
		case "tests":
			r.Next = Action{"inspect-test", "Inspect an existing test. Find the command your team uses to run it before adding another check.", "#adopt"}
		case "github-actions":
			if r.Next.ID == "define-behavior" {
				r.Next = Action{"inspect-workflow", "Inspect the workflow for an existing test command. It may use a test layout outside this search.", "#adopt"}
			}
		}
	}
	return r
}

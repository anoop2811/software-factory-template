package readiness

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReadiness(t *testing.T) {
	RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "Read-only project inspection")
}

// specs/006-project-readiness.md:130
var _ = ginkgo.Describe("Inspection limits", func() {
	ginkgo.It("uses one entry budget across nested directories including skipped names", func() {
		Expect(testEntries).To(Equal(20_000))
		path := ginkgo.GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(path, "src", "build"), 0700)).To(Succeed())
		for remaining, want := range map[int]Observation{1: unknown("entry limit"), 2: absent()} {
			dir, err := os.Open(path)
			Expect(err).NotTo(HaveOccurred())
			ginkgo.DeferCleanup(dir.Close)
			s := search{ctx: context.Background(), remaining: remaining, tests: true}
			Expect(s.find(dir, 0)).To(Equal(want))
		}
	})
	ginkgo.It("keeps the same reason when siblings are listed in opposite orders", func() {
		a, b := unknown("depth limit"), unknown("unreadable file")
		Expect(mergeUnknown(a, b)).To(Equal(mergeUnknown(b, a)))
		Expect(mergeUnknown(absent(), b)).To(Equal(b))
		Expect(mergeUnknown(a, absent())).To(Equal(a))
	})
	ginkgo.It("stops probes on budget expiry and discards the report on caller cancellation", func() {
		expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer stop()
		r := collect(expired, nil)
		Expect(r.Findings).To(HaveLen(14))
		for _, f := range r.Findings {
			Expect(f.Observation).To(Equal(unknown("time limit")))
		}
		Expect(r.Actions[0].ID).To(Equal("inspect-gaps"))
		s := search{ctx: expired, remaining: testEntries, tests: true}
		Expect(s.find(nil, 0)).To(Equal(unknown("time limit")))
		Expect(s.inspect(nil, "nested", 0)).To(Equal(unknown("time limit")))
		Expect(workflows(expired, nil)).To(Equal(unknown("time limit")))
		Expect(marker(expired, nil, "go.mod")).To(Equal(unknown("time limit")))
		_, err := metadata(expired, nil, ".git")
		Expect(err).To(MatchError(context.DeadlineExceeded))
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		report, err := Inspect(ctx)
		Expect(err).To(MatchError(context.Canceled))
		Expect(report).To(BeZero())
	})
})

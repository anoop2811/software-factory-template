package loop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// specs/008-verification-evidence.md:81
var _ = Describe("Recorded status counts", func() {
	It("drops counts only on a cleaned up status timeout with a live parent", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0700)).To(Succeed()) // #nosec G306 -- private test fixture needs owner execute permission to exercise timeout cleanup.
		env := map[string]string{"PATH": dir}
		changes, err := observeChanges(context.Background(), dir, env, 500*time.Millisecond)
		Expect(err).NotTo(HaveOccurred())
		Expect(changes).To(BeNil())
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = observeChanges(ctx, dir, env, time.Second)
		Expect(err).To(HaveOccurred())
	})
	It("keeps staged deletions even when they outnumber the remaining files", func() {
		counts, ok := statusCounts([]byte(strings.Repeat("D  deleted\x00", 100001)))
		Expect(ok).To(BeTrue())
		Expect(counts.Staged).To(Equal(100001))
		entry := map[string]any{requirementKey: "SHIP-50", "changes": map[string]any{"staged": json.Number("100001"), "unstaged": json.Number("0"), "untracked": json.Number("0")}}
		r := EvidenceReport{Head: strings.Repeat("a", 40)}
		r.readBinding(entry, "SHIP-50")
		Expect(r.Changes).To(Equal(&counts))
	})
	It("rejects partial, conflicted and malformed observations", func() {
		for _, input := range []string{"?? file\x00 M partial", "UU ours\x00", "M  \x00", "not a status\x00"} {
			_, ok := statusCounts([]byte(input))
			Expect(ok).To(BeFalse())
		}
		for _, n := range []any{json.Number("-1"), json.Number("1.2"), json.Number("99999999999999999999"), "PRIVATE"} {
			r := EvidenceReport{Head: strings.Repeat("a", 40)}
			r.readBinding(map[string]any{requirementKey: "SHIP-50", "changes": map[string]any{"staged": n, "unstaged": json.Number("0"), "untracked": json.Number("0")}}, "SHIP-50")
			Expect(r.Changes).To(BeNil())
		}
	})
})

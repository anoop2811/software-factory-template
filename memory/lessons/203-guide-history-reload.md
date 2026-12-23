# Exercise reload after navigating back

Test a sequence of topic links, Back, a different topic and reload when
changing guide navigation. Checking each link in isolation misses a failure
in the combined history. Also check focus and scroll restoration.

Observed 2026-12-23 UTC using local Playwright WebKit. A page mixing hash
navigation and pushState crashed on reload after branching from an earlier
entry. A minimal page reproduced it. Using native fragment entries and
replaceState for the scroll offsets passed that guide sequence in WebKit,
Chromium and Firefox. See Decision 222 in docs/DECISION_LOG.md:10108.

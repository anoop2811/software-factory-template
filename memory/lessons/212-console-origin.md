# Test private POSTs from the real browser

A hand-built HTTP request can hide a browser-specific Origin failure.
The policy preview received a null Origin in Firefox and WebKit with the
initial no-referrer request and returned 403. Keep checking the exact
loopback origin. Limit the request referrer to that origin so it cannot
contain the capability path.

Observed 2026-12-30 UTC using Playwright against the local Console. After
the change Chromium, Firefox and WebKit returned 200. See
internal/uicmd/web/policy.js:51 and docs/DECISION_LOG.md:10450.

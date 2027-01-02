# A live comparison has two moving inputs

A second task can receive a new check while the first task stays unchanged.
Keeping the first result alone lets the second silently slide from an older
selection to the newest record. Exercise both sides independently, including
the initial selection before the developer touches the check picker.

Observed 2027-01-02 UTC by replacing one task's local check list during a
Console comparison. Chromium, Firefox and WebKit cleared the comparison
after the correction. See internal/uicmd/web/checks.js:39 and
docs/DECISION_LOG.md:10531.

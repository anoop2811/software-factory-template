# Check the workflow annotation when a review never starts

A successful manual review can post coverage for a commit whose automatic
review never started. Check the triggering event and the run summary before
debugging provider credentials, model limits or test timeouts.

Observed 2026-12-21 UTC in the [automatic run](https://github.com/anoop2811/software-factory-template/actions/runs/50731065668)
for PR #217. The startup annotation identified GitHub's public-repository
policy for `pull_request_target`. The [trusted manual run](https://github.com/anoop2811/software-factory-template/actions/runs/50731111952)
completed for the same head. Review the [GitHub event policy](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target#default-policy-for-pull_request_target)
before changing any permissions. Keep PR code out of privileged workflows.

# Check the event policy when adversarial review starts no jobs

A PR can have passing code checks while its automatic adversarial review ends at
workflow startup. Open that run's annotation before investigating model limits.
On PR #195, GitHub's public-repository event policy blocked `pull_request_target`
before any review job ran. Dispatching the repository's existing review workflow
from trusted `main` produced a report naming the exact PR head.

Observed 2026-12-03 via the [startup annotation](https://github.com/anoop2811/software-factory-template/actions/runs/47132194618),
the [manual run](https://github.com/anoop2811/software-factory-template/actions/runs/47133008970)
and the [review report](https://github.com/anoop2811/software-factory-template/pull/195#issuecomment-7382397022).
See [GitHub's event policy](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target#default-policy-for-pull_request_target).

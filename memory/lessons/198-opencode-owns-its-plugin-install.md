# Separate setup from client startup

Audit the committed OpenCode manifest separately from the working copy.
A client startup can add its own SDK even when the Factory hook uses only
built-ins. Check the clean initializer output before starting the client,
then inspect the client-managed files separately.

Source: [OpenCode 1.18.23 loader](https://github.com/anomalyco/opencode/blob/v1.18.23/packages/opencode/src/config/config.ts#L438-L450),
fetched 2026-12-21. See docs/DECISION_LOG.md:9847.

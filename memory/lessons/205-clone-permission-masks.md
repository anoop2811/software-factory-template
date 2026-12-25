# Exercise setup in a clone made with a restrictive umask

Run Git in a child process with `umask 077` and compare the resulting public
modes, file identities and index before and after setup. Run the installed
launcher too. Passing the initial file comparison alone cannot establish
that the pinned runtime will admit its installation descriptor.

Observed 2026-12-25 UTC during v0.4.1 qualification on macOS arm64. The same
commits cloned under 022 and 077 had identical contents but different file
modes. The original CLI refused the latter. See docs/adr/0158-developer-checkout-permissions.md:14.

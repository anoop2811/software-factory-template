# Check coverage independently of the pairing table

The first roadmap audit compared rows to a hand-written map that shared the
same omission. Both left out UX12. Extract IDs from numbered delivery rows
only and compare the sorted list, including duplicates, to the full expected
range before checking individual pairings. A mention in historical progress
does not assign a feature.

Observed 2026-12-27 on [PR 231](https://github.com/anoop2811/software-factory-template/pull/231#issuecomment-8128648302).
The independent range check rejected [2ec110d](https://github.com/anoop2811/software-factory-template/commit/2ec110dbdab6eaeeab756f2db5c8b0e2589a2476) and passed after assigning
UX12 to F21. The pairing belongs in [the roadmap](../../docs/FEATURE_ROADMAP.md#delivery-order).

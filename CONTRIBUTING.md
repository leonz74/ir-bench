# Contributing Scenarios to IR-Bench

1. **No synthetic/self-written product tests**: New scenarios must use either `external_public_dataset` (with pinned commit SHA, upstream license, and download script entry) or `human_lab_execution` (human-run red-team lab telemetry with documented execution notes).
2. **Evidence stay outside git when third-party GPL**: Add upstream fetch entries + SHA-256 checksums to `scripts/fetch_datasets.sh` and `scenarios/checksums.sha256` rather than committing non-Apache third-party binaries directly.
3. **Never tune ground truth to match agent bugs**: Discrepancies surfaced by `ir-bench` must be filed as issues against `auto-ir-agent`, never masked by relaxing `ground_truth.json`.

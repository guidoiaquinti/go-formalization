# Independent review of `time.readFile`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFiles.lean) · [Comparison](../../../difftest/time/zone-files/check.go)

Evidence SHA-256: `d266b73fc9e9155e175712efc994c406202462ed050aafa4e2323e179f7960b4`

Empty input returns nil and the exact ten MiB limit is admitted. The adjacent oversize fixture checks the named size error and nil return. Native Go also compares exact data for readable files and preserves missing-file error identity.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.

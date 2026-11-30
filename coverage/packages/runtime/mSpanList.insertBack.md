# Independent review of `runtime.mSpanList.insertBack`

**Verdict: FAITHFUL**

Evidence SHA-256: `6161dfbadd438df3ed899cc97dae8a3a986b142e456b60d0e0ead91b311a9b0a`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1893–1908`. Appending updates the old tail’s next link and preserves the old first span. A previous-only link is sufficient to trigger the exact fatal guard.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

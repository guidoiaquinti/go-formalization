# Independent review of `runtime.mSpanList.takeAll`

**Verdict: FAITHFUL**

Evidence SHA-256: `9eb0e5f0f231213f0d8e2f6d93d1f475cc56476cffb44dd0159207f04259fbf8`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1912–1933`. Moves all source ownership to the destination, prepends the source order, and clears the source endpoints. The independent move checks every link and both headers, and a head-empty source with a stale tail is left unchanged.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

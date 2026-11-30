# Independent review of `runtime.mSpanList.isEmpty`

**Verdict: FAITHFUL**

Evidence SHA-256: `a52b43d0d8502583ac4d18c646dd358618dd96205ac11e3615cbf807c0abdb31`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1871–1873`. Only the first pointer controls emptiness. The independent case with a nil first and nonnil last reports true and preserves both headers.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

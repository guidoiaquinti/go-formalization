# Independent review of `runtime.mSpanList.remove`

**Verdict: FAITHFUL**

Evidence SHA-256: `86fae7901892fa60226512e5e7e4fac5e1ed8bb6de3f476e73f102be7cdb43bb`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1850–1869`. Reconnects both neighbors and clears the removed span links and owner. The independent cases check an interior unlink and the exact fatal diagnostic when ownership belongs to another list.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

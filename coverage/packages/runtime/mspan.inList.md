# Independent review of `runtime.mspan.inList`

**Verdict: FAITHFUL**

Evidence SHA-256: `a2850ce2f84c76d4269abd0a2f2f4f4973761e649b056e1282b3295059a1a729`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1833–1835`. Only the owner controls membership. A single-node span with neither neighbor reports true, while a span with a next link and no owner reports false.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

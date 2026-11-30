# Independent review of `runtime.mSpanList.init`

**Verdict: FAITHFUL**

Evidence SHA-256: `73c0afe757201c393ef2007a206a4763445d2c5bd859502fd636a6e389a615e4`

Reviewed pinned Go 1.27.0 `src/runtime/mheap.go:1845–1848`. Clears both endpoints without changing any stored span link or owner. An exact literal checks the detached header against retained links and an untouched other list.

On pinned darwin/arm64, the focused Lean build and 30,015 state snapshots plus eight original fatal subprocesses passed. The independent control passed 12 exact Go and Lean cases, including three fatal subprocesses with exact diagnostic lines and exit status 2, and rejected 12 alternatives. Source and destination are distinct. [Independent control](../../../difftest/runtime/span-list/review/main.go)

# Independent review of `go/types.cloneFunc`

**Verdict: FAITHFUL**

The pinned helper dereferences its source, shallow-copies the descriptor, replaces the type, and stores the source's origin. `Func.Origin` falls back to the source itself for an original declaration. The model preserves metadata and distinguishes the two origin branches for every tracked source identity and replacement. The nil model outcome is rendered as a nil-pointer panic by the differential driver. Storage identities are local to a single comparison. The proof does not model a global allocation sequence or validate subsequent operations on a replacement descriptor. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/go/types/subst.go#L418-L423) · [Pinned origin method](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L458-L463) · [Model](../../../lean/GoLean/Go/Types/CloneFunc.lean)

The exact in-package comparison passed all 59 deterministic profiles on Go 1.27.0 darwin/arm64. The author fixture compares the complete copied native struct and checks the pre-call source snapshot. It also checks the runtime panic class for a nil source. The independent control builds its own descriptor and uses two successive clones with distinct replacement types, including nil. It checks metadata, declaration identity, and source independence after editing the second copy. The pinned behavior passed both stages. An immediate-source origin failed the second stage, while ignoring the replacement type, returning the source pointer, and dropping the no-interface flag each failed both stages. The nil-source control observed a runtime error. [Comparison](../../../difftest/go/types/clone-func/testdata/clone_func_test.go) · [Runnable control](../../../difftest/go/types/clone-func/control/main.go)

Replacing the Lean origin fallback with the immediate source identity failed to compile `cloneFunc_instantiated`. The unmodified model compiled and agreed with native Go.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=cloneFunc
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/clone-func/control
```

Evidence SHA-256: `b834232b82b40ba723e0c65e748ceb350092dc00cd6e2e3ee64e7383478be9fe`

# Independent review of `runtime.moduledata.funcName`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source returns an empty string for offset zero, otherwise takes a NUL-terminated string at the specified byte offset. The two equations cover the reserved value and every name with an in-range positive offset and a first terminator. The model preserves bytes, including multibyte names and offsets within table entries. Bounds failures, missing terminators, and backing storage aliasing remain outside scope. [Model](../../../lean/GoLean/Runtime/ModuleFunctionName.lean) · [Comparison](../../../difftest/runtime/module-function-name/check.go)

All 60,005 pinned Go and interpreted Lean cases and four independent model controls passed. Treating zero as a regular offset, shifting the offset by one, and keeping non-NUL bytes after a terminator failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 1, 2 and 2, respectively. [Reviewer control](../../../difftest/runtime/module-function-name/review/main.go)

Evidence SHA-256: `a9cf12793ce650e208c5a47febaaef10da4aca6f78bc8caf805181ddf0580aec`

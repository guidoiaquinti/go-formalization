# Independent review of `runtime.funcname`

**Verdict: FAITHFUL**

The pinned helper returns an empty string when the function descriptor is absent. Otherwise the module helper handles the reserved zero offset and returns bytes up to the first NUL at a nonzero offset. The Lean proof quantifies over arbitrary valid table prefixes and NUL-free names. It preserves byte values, including the bytes of a multibyte character. Trusted metadata and valid offsets are part of the stated domain. The model omits backing storage identity. [Runtime lookup](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L1145-L1150) · [Module name lookup](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L757-L762) · [Model](../../../lean/GoLean/Runtime/RawFunctionName.lean)

All 16 exact in-package Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The author fixture uses genuine compiled function metadata and checks raw generic, method, and Unicode names. The independent control uses a bounded static table with a nonempty string at reserved byte zero, two distinct nonzero names, and a nonzero offset that points directly to a terminator. It also checks an absent descriptor. All five pinned controls passed. Skipping validity and decoding the reserved offset each failed one control. Always using the first nonzero name failed two. Reading through the terminator failed three. Removing the NUL cutoff from the Lean model failed to compile the general byte-prefix theorem. [Comparison](../../../difftest/runtime/raw-function-name/check.go) · [Runnable control](../../../difftest/runtime/raw-function-name/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=funcname
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/raw-function-name/control
```

Evidence SHA-256: `bd5fc0d95dd7b847cb516adc9425927e6208136a469feb6e4224b7f1927d4761`

# Independent review of `runtime.environ`

**Verdict: FAITHFUL**

Evidence SHA-256: `4b00586c00b0a5a73d1cc7e600baae891c64fd97ea1f0b6c88ab005e4ba36827`

The pinned implementation returns the saved startup environment slice. The model's `environ_preserves` theorem proves that the projection preserves every entry in order. The Go overlay calls the runtime declaration through a test-only bridge in two owned child processes. It compares all startup entries and independently checks the backing identity and contents after changing the child's live environment. The claim covers projected contents, and the backing identity check is direct Go evidence.

The exact selector passed all 22 shared rows on Go 1.27.0 for darwin/arm64, including two environment profiles. The reviewer control uses a separate synthetic startup list with duplicate entries, an embedded equals sign, Unicode and a bare entry. The actual runtime preserves the expected list, and comparison would reject each of three alternatives that sort the list, drop a duplicate, or substitute the live process environment. The control checks startup slice identity before and after a child-only environment update. The tested fixture does not depend on the caller's environment.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=environ
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/runtime/env-reparse/review/main.go
```

[Model](../../../lean/GoLean/Runtime/EnvReparse.lean) · [Comparison](../../../difftest/runtime/env-reparse/check.go) · [Reviewer control](../../../difftest/runtime/env-reparse/review/main.go)

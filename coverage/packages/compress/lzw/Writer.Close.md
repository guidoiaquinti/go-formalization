# Independent review of `compress/lzw.Writer.Close`

**Verdict: FAITHFUL**

The independent review checked prior error handling and closure, saved-code or initial-clear emission, width advancement, EOF, final-byte and flush ordering. The equations fix the complete modeled state at each failure. The MSB control distinguishes failed EOF, which preserves 0xa0000000 and attempts no final byte, from failed final-byte output, which leaves 0xa0 after one byte attempt. Neither path flushes or performs work on a repeated Close.

The scoped Go 1.27.0 darwin/arm64 comparison passed 2,016 deterministic profiles, and the reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

Evidence SHA-256: `bf46cb3ec2c566f0282dab963edbc0b3482b18f30f33aa6721e8b56cdfa32c97`

## Previous HOLLOW verdict

The closed-receiver theorem and one width-growth fixture pass. The latter requires a width-four EOF after a width-three pending code. Any change that flushes after a partial-byte write failure could preserve both theorems. The general ordering and error propagation for code, final-byte and flush attempts remain unproved.

Go 1.27.0 on darwin/arm64 agreed with Lean on 2,016 deterministic profiles. The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-flow
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/flow-review
```

## Previous review

The pinned function marks the writer closed before delegating, emits the pending code, performs code-index advancement, and sends EOF before flushing. The independent control closes the writer from a known previous write and requires that EOF use width four, after a width-three final pending code. Bypassing the increment result before EOF fails the theorem. The registered comparison separately exercises the final-byte and flush failure branches.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct fixture. 2,016 deterministic combinations of initial state, bit order, code failures, final bits and byte/flush failures. No seeds.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.Close
```

Previous evidence digest `36226464dd326d14f9a3de487e2939cf3888cdca90e8adbb4863ffe6bf03329b`.

Previous evidence digest `42e4a36a1b6e9e8a97295e1cebb8363c487f4ccc01bab1685ab57756594b6416`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.

# Independent review of `compress/lzw.Writer.Write`

**Verdict: FAITHFUL**

The independent review checked that the trace accounts for literal validation, opening clear, every hit and miss, deferred code, and sticky versus nonsticky failure. A saturated dictionary reset continues without inserting the current miss. The native control distinguishes a failed opening clear, which retries and produces code attempts [4, 4], from a failed ordinary emission, which makes the next Write return the stored error with attempts still [4, 1].

The scoped Go 1.27.0 darwin/arm64 comparison passed 53,016 cases, including 2,016 boundaries and 17,000 per seed, and the reviewer control passed. PCG seeds were (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

Evidence SHA-256: `5f9c84beb3f790041a7a22d8a9072124c65efa1d49d4b1de8704594e932c6ce7`

## Previous HOLLOW verdict

The universal theorem treats a preexisting sticky error. The other theorem tests one matched-code trace for input 1,2,1,2. A change that makes an opening clear callback failure sticky would satisfy both registered theorems. The advertised invalid-literal, dictionary hit and miss, and callback error transitions need general theorems. The flow control passed the fixed three-emission trace and confirms deferral of code six.

Go 1.27.0 on darwin/arm64 agreed with Lean on 53,016 profiles, including 2,016 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0), and (2027, 0). The registered reviewer control passed. [Model](../../../../lean/GoLean/Compress/Lzw/WriterFlow.lean) · [Comparison](../../../../difftest/compress/lzw/writer-flow/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/writer-flow
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/compress/lzw/flow-review
```

## Previous review

The pinned loop sends the opening clear code and emits only on a dictionary miss once input has been validated. The independent trace for input 1,2,1,2 requires three width-three emissions and defers the matched code six. Failing to reuse the matched dictionary code breaks the new theorem. The comparison substitutes a traced code callback and a logical dictionary, with packing covered by the separate writer-state checks.

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct fixture. 2,016 deterministic boundaries and 17,000 per PCG seed (17,0), (103,0), (2027,0), for 53,016 profiles.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Writer.Write
```

Previous evidence digest `265cb6108229ee0355033ce3b3af04c76b0a50c57d60ab97dd1100c33258b223`.

Previous evidence digest `44d1b972f61efec17f4bc1c7d3997aeaa3742d45c5b9f4d4a689f79c30f0817a`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.

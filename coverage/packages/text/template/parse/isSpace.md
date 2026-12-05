# Independent review of `text/template/parse.isSpace`

**Verdict: FAITHFUL**

The pinned implementation compares the signed rune to ASCII space, horizontal tab, carriage return and line feed. The corresponding theorem proves membership in exactly that four-element set for every integer, including all signed Go rune values. This claim concerns the classification predicate and leaves lexer state outside its scope. [Model](../../../../../lean/GoLean/Text/Template/Parse/RuneClassification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 60,282 signed rune inputs. It directly calls the unexported function through a same-package fixture and checks the compiled Lean result against a four-way switch. The domain covers all 256 Latin-1 values, 26 additional boundary values, and 20,000 samples per PCG seed pair `(17, 0)`, `(103, 0)` and `(2027, 0)`. The samples span the code point range and full signed 32-bit rune range. [Comparison](../../../../../difftest/text/template/parse/rune-classification/check.go)

The replayable control passed 12 explicit cases against unmodified Go. Replacing the condition with Unicode whitespace classification made vertical tab U+000B return true. The same fixture caught the exact failure. [Reviewer control](controls/RuneClassification/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=isSpace
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/parse/controls/RuneClassification/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `7c47101e058d8f4154cdd155ed9babf1adc06d32ff10c3911933b8d44f1b19d4`

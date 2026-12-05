# Independent review of `go/types.Initializer.String`

**Verdict: FAITHFUL**

The pinned method writes variable names as stored in receiver order, separating entries with comma-space. It then writes space-equals-space and delegates to `WriteExpr`. Accessing the LHS of a nil receiver panics. Accessing the name of a nil LHS entry panics at that entry. The buffer is local and is unavailable if the method panics. [Go 1.27.0 implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/api.go#L454-L471)

The `framing` theorem specifies the complete byte sequence for arbitrary lists of names, using list intercalation independently of the model's recursive writer. Its RHS is the existing expression writer on the claimed bounded shapes. The `nilName` theorem covers a missing variable after any valid prefix. The `nilReceiver` theorem covers every modeled RHS. Typed nil AST nodes, unsupported printing internals, and runtime panic details are outside this review's scope. [Model and proofs](../../../../lean/GoLean/Go/Types/InitializerString.lean)

On Darwin arm64 with Go 1.27.0 and Lean 4.35.0, `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Initializer.String` passed 61,876 profiles, including exhaustive name lists of length zero to three over five representatives for 12 AST fixtures, two real `types.Info.InitOrder` entries, and 20,000 profiles per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control compares eight literal expectations against native Go and the compiled Lean executable. It checks nil receiver and nil variables first, in the middle and last, nil and allocated-empty LHS, an empty variable name, unqualified package names, Unicode RHS bytes, and exact framing around NUL, invalid UTF-8 and a comma inside a stored name. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/initializer-string/review` after building the exact target. [Reviewer control](../../../../difftest/go/types/initializer-string/review/main.go)

Four separate Lean mutations failed kernel checking. Removing the separator's space failed `writeNames_join`, which is used by `framing`. Removing the spaces around equals failed `framing`. Skipping nil variables failed `nilName`. Treating the nil receiver as an empty initializer failed `nilReceiver`. The control's three-name raw-byte case distinguishes both separator mutations. The nil-pointer cases distinguish the two panic mutations.

Evidence SHA-256: `3f385d599b018be1aa11705340c14fcf14d1b4db94944dc72bc186cb65e346d1`

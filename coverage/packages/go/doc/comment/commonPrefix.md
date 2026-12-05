# Independent review of `go/doc/comment.commonPrefix`

**Verdict: FAITHFUL**

The pinned source advances through matching bytes while both strings have bytes left, then returns the left prefix at that index. The model traverses the two byte lists together, and the theorem identifies its result with the first components of the initial equal pairs of their zip. Zip ends at the shorter input, so this characterizes the longest common prefix for all finite byte sequences. The claim is about returned bytes. Backing storage and string header identity are outside its scope. [Model](../../../../../lean/GoLean/Go/Doc/Comment/LexicalBytes.lean)

On pinned Go 1.27.0, darwin/arm64, the comparison passed all 60,009 prefix pairs against independently derived byte prefix expectations. Nine fixed pairs include empty inputs, proper prefixes in both directions, a mismatch within UTF-8 encoding, and invalid UTF-8 with a leading NUL. The other cases use 20,000 pairs each from PCG seeds `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Comparison](../../../../../difftest/go/doc/comment/lexical-bytes/check.go)

The shared control exercises four prefix cases and four identifier byte cases against pinned Go. A source overlay that stops one byte early on the left input returns an empty prefix for `("a", "ab")` where `"a"` is required. The control checks the exact failure. [Reviewer control](controls/LexicalBytes/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=commonPrefix
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/LexicalBytes/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `bc4187166b5b0a6aa6998f4c6084f57edaae041a58cbc5019136e72d5b03be16`

Independent revalidation checked the pinned source and registered theorem, and passed 60,009 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.

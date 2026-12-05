# Independent review of `encoding/gob.gobEncoderType.string`

**Verdict: FAITHFUL**

The pinned method reads the promoted `Name` field of the non-nil descriptor. The theorem quantifies over arbitrary byte lists and modeled IDs and specifies exactly that byte-list result. The model covers local descriptor formatting. Registration, nil receivers, concurrency, and wire inputs are outside the claim. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L332-L346) · [Lean model](../../../../lean/GoLean/Encoding/Gob/GobEncoderTypeString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 536 deterministic cases in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=gobEncoderType.string`. Every one-byte name and twelve representative strings were checked on both staged and registered descriptors. The independent in-package control passed 30 calls. It crosses five stored signed ID values, including both int32 extrema, with empty and mixed raw-byte names. It checks the result before and after a local rename and verifies field preservation on the initial call. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/gob-encoder-type-string/review`. [Reviewer control](../../../../difftest/encoding/gob/gob-encoder-type-string/review/main.go)

The kernel rejected separate mutations that drop the first name byte and suppress names when the ID is negative. The native control distinguishes both at ID −1 with a name beginning with NUL.

Evidence SHA-256: `fd569c9619c69b288e57369b9b150b567bb9b57ed8480dfc041c93c2c7bd5ccf`

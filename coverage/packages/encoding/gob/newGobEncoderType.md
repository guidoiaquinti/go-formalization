# Independent review of `encoding/gob.newGobEncoderType`

**Verdict: FAITHFUL**

The pinned constructor creates a descriptor with the supplied name and ID zero. Since its ID initially equals zero, `setTypeId` assigns the old registry length narrowed to the signed 32-bit type ID and appends the same descriptor pointer. The model fixes the exact descriptor fields and appended registry, and establishes that represented earlier entries and consecutive new descriptors have distinct identity tokens. Existing identities are represented by their earlier positions, distinct from the descriptor's stored type ID. [Constructor](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L332-L340) · [ID assignment](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L197-L205) · [Lean model](../../../../lean/GoLean/Encoding/Gob/NewGobEncoderType.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 51,436 equal-name call pairs in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=newGobEncoderType`. The inputs include twelve boundary names crossed with five lengths and three spare capacities, all one-byte names, and 17,000 random raw-byte names and layouts per PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control passed six constructor calls. It checks an initially nil registry, equal empty names, both reallocated and spare-capacity appends, a prefix with an ID intentionally unrelated to its position and a nil slot, and exact returned-pointer aliasing under mutation. Both fixtures restore the prior local registry inside the type lock. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/new-gob-encoder-type/review`. [Reviewer control](../../../../difftest/encoding/gob/new-gob-encoder-type/review/main.go)

Using the new length to assign IDs, discarding the previous registry, and reusing a descriptor identity token each failed kernel checking. Local serialized registry metadata is the scope. Runtime allocation, concurrency and wire behavior are outside it.

Evidence SHA-256: `0d0f1175a1c7d7233ee0c626c5ac747eb0c47b33aa106ab5b9022b7ace66a1a0`

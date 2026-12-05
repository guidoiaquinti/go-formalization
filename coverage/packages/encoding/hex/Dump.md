# Independent review of `encoding/hex.Dump`

**Verdict: FAITHFUL**

## Current revalidation

The successful streaming trace agrees with the 16-column layout theorem. The native control checks literal output for a two-row dump. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `15196006f5aa47360ab2989d3d0cf3ec5d7582863fae0b5e3ab2ff606227eab7`

The independent review checked the successful streaming trace against the declarative 16-column layout. The theorem fixes the offset bytes, hexadecimal fields, column gaps, printable ASCII and partial-row padding for all byte lists. A changed cursor after a complete row fails the proof. The native control checks an exact 17-byte dump spanning two rows.

The comparison and reviewer control passed on Go 1.27.0 darwin/arm64. The comparison covered 51,018 profiles, including 18 boundaries and 17,000 per PCG seed pair (17, 0), (103, 0), and (2027, 0). [Model](../../../../lean/GoLean/Encoding/Hex/Dump.lean) · [Comparison](../../../../difftest/encoding/hex/dump/check.go) · [Reviewer control](../../../../difftest/encoding/hex/dump/review-constructor/main.go)

Previous evidence digest `96731799231e4fbe1abf0f435dc3ddcd17c5f5d3f36172be92767eae373f3382`.

## Previous HOLLOW verdict

The pinned function returns early for empty input. Otherwise it sends the data through one Dumper Write and Close using a string builder. The model collects the successful write and close calls in order. The independent control compares the complete two-line output for 17 bytes, observing the second offset, byte-column gap, final-line padding, printable text and DEL replacement. It also checks nil and empty inputs and preservation of the original bytes. Removing the expanded gap at column eight failed the kernel proof for a single-byte dump, where that column is padded.

The shared comparison covers 51,018 stream and layout profiles and three constructor classes on Go 1.27.0 darwin/arm64. Sampled cases use PCG seeds (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/encoding/hex/dump/review-constructor`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems fix the empty output and a single ASCII byte layout. They do not determine the nonempty output in general. For example, the layout after a complete sixteen-byte row could change without affecting either theorem. The differential and control check larger buffers and exhibit the missing scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `864ee9f345f1006cda4f9bf76fe38abc80008fc48eed85f2ae3cbf8f61e6abdb`.

# Independent review of `encoding/hex.encoder.Write`

**Verdict: FAITHFUL**

## Current revalidation

The trace proof follows 512-byte input chunks and writer count credit, without retrying a short successful write. The native control checks a short write and sticky error. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `05aa29bdb4ff9e7d9e9b9c8daa851c59d257de343fa96d7a17b8b9798dd78fbf`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `a4f3334f74617b2a3cae87b7c8d7ecb3234744fb2647556153d232f55b2efb5d`.


The trace accounts for every 512-byte chunk, the encoded callback contents, dividing each credited count by two, and stopping at the first error. A short successful write moves to the next chunk. The control checks sticky failure suppressing later calls. The integrated comparison passed 51,013 profiles.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Streams.lean) · [Comparison](../../../../difftest/encoding/hex/streams/check.go) · [Reviewer control](../../../../difftest/encoding/hex/streams/review/main.go)

Previous evidence digest `4e38acbecb6724666931c62f84be554ccacc92710638d30a0b0070e44214972f`.

## Previous HOLLOW verdict

The pinned method encodes chunks of at most 512 source bytes and credits the returned encoded count rounded down separately for each chunk. It advances by the entire source chunk after a short successful delegate write. The model retains the delegated byte slices and sticky error code. The independent writer credits three bytes on each of two chunks, with an error on the second. The encoder must return two, encode the correct tail, and persist the original error without further calls. Rounding each return up failed the partial-count theorem.

The exact scoped comparison and independent overlay passed on Go 1.27.0 darwin/arm64. The shared comparison covers three constructor interface classes and 51,013 profiles per stream method, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Run the independent fixture via `go run ./difftest/encoding/hex/streams/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems establish rejection of a nonempty write with a sticky error and one partial/error outcome on a two-byte source. They leave multi-chunk progression and successful short-write behavior open. For example, a variant retrying short successful writes while preserving those two proved cases could satisfy both. The Go comparison exercises general script modes and chunk boundaries.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f197d4b4472b3b0dbcd8c77eef3820cbe0a1cd1820e258eeaea1aa568d327ff6`.

# Independent review of `encoding/hex.NewEncoder`

**Verdict: FAITHFUL**

## Current revalidation

The constructor proof preserves prior slots, retains delegate identity, initializes scratch state and performs no writes. The native control inspects initialization and identity. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `f2b66e21c8a2238d97472e5767f03d8b7c2cf9f2e2643888175d8c7600fea8d7`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `6ceb4a59ddda6ef7df98eb644c712cf47433be8e4d135212e95b94e3a02b2bc5`.


The theorem proves both the complete initialized state and a fresh allocation that preserves all occupied slots and the writer trace. The native check distinguishes two pointers and verifies that modifying one staging buffer leaves the second zeroed. All three native delegate classes and the shared control passed.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Streams.lean) · [Comparison](../../../../difftest/encoding/hex/streams/check.go) · [Reviewer control](../../../../difftest/encoding/hex/streams/review/main.go)

Previous evidence digest `86d6b58da959ba42f4d43e9ec3a1b59f687c072b06497f6d3c79e44c7cbf596f`.

## Previous HOLLOW verdict

The constructor stores the incoming writer interface and relies on zero initialization for the staging array and sticky error. The model contains the abstract interface identity, error code and all 1024 zero bytes. The native control observes these fields and checks that no writer call happens. It also checks allocation separation and nil-writer retention. Changing the default error code failed the initialization theorem.

The exact scoped comparison and independent overlay passed on Go 1.27.0 darwin/arm64. The shared comparison covers three constructor interface classes and 51,013 profiles per stream method, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Run the independent fixture via `go run ./difftest/encoding/hex/streams/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorem fixes delegate identity, nil error and zero scratch for a projected state tuple. The claim also promises a freshly allocated object and no delegate call. No constructor heap identity, prior object or call effect participates in the theorem. Returning a cached encoder with the same projected state would satisfy the theorem; the native fixtures separately detect that.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `99401c19ade600cb12defbb433818959e32dd3db2fbb9aec941bc845fcbea412`.

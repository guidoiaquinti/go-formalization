# Independent review of `encoding/hex.NewDecoder`

**Verdict: FAITHFUL**

## Current revalidation

The constructor proof fixes fresh allocation, reader identity, nil pending input and zeroed storage without a delegated read. The native control checks the initialized state. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `01dc4a4ab72a0f2ffccdd36eec53cd5b5606fa2ea140a38ceea9ccc28ac0c877`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `6677294965744bc8d5e916e0d58e128b498401181eeb4fd2d0d111d86908f409`.


The allocation theorem fixes delegate identity, nil pending input, nil sticky error, zero scratch, zero calls and distinct successive allocation tokens. The integrated comparator observes pointer inequality and zero delegate calls. Three delegate classes and the shared control passed.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Streams.lean) · [Comparison](../../../../difftest/encoding/hex/streams/check.go) · [Reviewer control](../../../../difftest/encoding/hex/streams/review/main.go)

Previous evidence digest `1ce4d0dcbb05651b70561d2e3e177e3412d68e0766363f4750ea10fc7174ac08`.

## Previous HOLLOW verdict

The constructor stores the incoming reader interface and leaves the pending slice nil, with a zeroed backing array and nil error. Those fields agree with the model. The independent fixture checks the concrete type, the original reader pointer and absence of calls, then checks a distinct allocation with a nil reader. Changing the initial pending slice from nil to empty failed the theorem.

The exact scoped comparison and independent overlay passed on Go 1.27.0 darwin/arm64. The shared comparison covers three constructor interface classes and 51,013 profiles per stream method, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Run the independent fixture via `go run ./difftest/encoding/hex/streams/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorem fixes delegate identity, nil error, nil pending and zero scratch for a projected state tuple. The claim also promises a freshly allocated object and no delegate call. No constructor heap identity, prior object or call effect participates in the theorem. Returning a cached decoder with the same projected state would satisfy the theorem; the native fixtures separately detect that.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `4825b0247afa890ba9b2f4beebbdb5acc2cabe11d7e344408a360320276e10b1`.

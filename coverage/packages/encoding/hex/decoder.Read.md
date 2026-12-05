# Independent review of `encoding/hex.decoder.Read`

**Verdict: FAITHFUL**

## Current revalidation

The refill and error proofs match the pending-byte threshold, exact read request and delayed error reporting. The native control checks deferred invalid odd EOF and verifies that an earlier invalid pair takes priority over a valid final digit. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `5a2c0610b39576264a987a24f0930f033df417b9584cf13c4c43b3b4babac1db`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `98b2fa5ccfd616192aa4f7ca28ed10ba2a59f7238063a20d93695e3543364795`.


The two general equations fix when refill occurs, the request size, the bounded decode, the odd-EOF classification and when errors surface. The control verifies both decoding a complete pair before exposing an invalid tail and draining buffered bytes without reading again. The integrated comparison passed 51,013 profiles.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Streams.lean) · [Comparison](../../../../difftest/encoding/hex/streams/check.go) · [Reviewer control](../../../../difftest/encoding/hex/streams/review/main.go)

Previous evidence digest `2dbf47d2d24d6df5623c58048943d47ea3eb55d252fc47e7ea6ec58f99f1e68d`.

## Previous HOLLOW verdict

The pinned method refills only when fewer than two input bytes remain and no error is sticky. The output count limits the decoded slice. Complete pending pairs suppress earlier errors, and a decode error discards input and supersedes the pending error. The independent reader splits a pair over two reads and appends an invalid odd EOF byte. It checks read sizes, deferral across an empty destination, trailing byte preservation, and first decode error priority. Exposing the final error before draining complete pairs failed the deferral theorem.

The exact scoped comparison and independent overlay passed on Go 1.27.0 darwin/arm64. The shared comparison covers three constructor interface classes and 51,013 profiles per stream method, including 17,000 per PCG seed (17,0), (103,0), and (2027,0). Run the independent fixture via `go run ./difftest/encoding/hex/streams/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems cover a fixed example of deferred exposure, two one-byte EOF errors, and one odd-prefix completion output. They leave general refill eligibility and request size, output and pending progression, and replacement/discard on an invalid pair open. The native fixtures test those behaviors without an input-quantified theorem establishing them.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `507b8c8ad35978ca87e6ec4840fa4067926f5004fcce079d6756c599f642a42c`.

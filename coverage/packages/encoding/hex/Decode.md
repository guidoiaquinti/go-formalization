# Independent review of `encoding/hex.Decode`

**Verdict: FAITHFUL**

## Current revalidation

The model checks both nibbles before touching the destination, retains complete earlier pairs, and distinguishes invalid-byte and odd-length outcomes. The native control exercises error priority with a short destination. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `429b9a972233dc3ed870c08d532554c52726c639e660e94d4d39cc95b1be0c14`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `b2bccf5e719d825449c3d9d1d13eb6bb45cd4a6a0f24c2421ea82651d72e3164`.


The universal theorem matches destination writes and the untouched tail to the source’s successfully decoded prefix. Comparing slot count with prefix length fixes panic and error precedence. Changing the no-slot branch to report an invalid digit fails the theorem. The integrated comparison passed 116,806 profiles and the native control.

The registered evidence passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Encoding/Hex/Decoding.lean) · [Comparison](../../../../difftest/encoding/hex/decoding/check.go) · [Reviewer control](../../../../difftest/encoding/hex/decoding/review/main.go)

Previous evidence digest `1fde43a3a3d0a34ba692dbb8109279acd2c38ba99514b5946c67ac9a3e334a9e`.

## Previous HOLLOW verdict

The pinned method validates each digit of a complete pair before indexing the destination. After a partial write, an invalid low digit therefore takes precedence over a missing destination slot. The reviewer surface checks this against a separate case with a valid second pair that panics without changing the guard byte. Replacing the invalid low byte result with a length error failed the Lean branch theorem.

On Go 1.27.0 darwin/arm64 the exact comparison passed 116,806 profiles, including exhaustive inputs through two bytes and 17,000 inputs per PCG seed (17,0), (103,0), and (2027,0). The independent overlay passed via `go run ./difftest/encoding/hex/decoding/review`.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered equations characterize a valid pair when a writable slot exists, an invalid high or low byte, and a final invalid byte. There is no registered equation for a valid pair with no writable slot, a final valid odd byte, or empty success. The claim includes those branches. For example, the equations do not require `Decode(nil, []byte("00"))` to panic, and the Go control expressly checks that case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `cdda974d03feb2da94097ae05348b5a18f25db8a441d28425f03460841395a03`.

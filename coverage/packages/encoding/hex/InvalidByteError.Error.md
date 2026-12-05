# Independent review of `encoding/hex.InvalidByteError.Error`

**Verdict: FAITHFUL**

## Current revalidation

All 256 byte values agree with the pinned printable-rune format. The native control distinguishes the nonprinting soft hyphen from a quoted printable suffix. The pinned target replay passed the comparison and reviewer controls on Go 1.27.0, darwin/arm64.

Evidence SHA-256: `7440c9e79b902e3b3582d483667e8418ae812bdf8ba41fae513e488c206a085f`

## Earlier revalidation

The independent review checked that the layout and checkpoint proofs preserve the existing evidence scope. The pinned integrated replay passed.

Previous evidence digest `970960ae686ca92f81efb08d3edd1d5cf91efa3e4963793f2d13e736c2a2cca9`.


## Earlier revalidation

Independent review confirmed the existing proof and claim scope. The integrated Go 1.27.0 darwin/arm64 replay passed. The comparison exhausted all 256 receivers. The control distinguishes the printable range and exclusion of soft hyphen.

Previous evidence digest `2c00dc6a89d4d88f9bf85a679375498272a3e64d0eb24b70d6d69c30729b10dc`.


## Current independent review

The pinned conversion uses the alternate Unicode format on the byte converted to a rune. The exact theorem checks all byte receivers against a literal hexadecimal alphabet and fixes the quoted-rune suffix. The independent Go oracle constructs numeric text with FormatUint and the fixed suffix. A same-width digit substitution changes the asserted text, and printing soft hyphen fails the native control. All 256 cases and the control passed.

The comparison and control passed on Go 1.27.0 darwin/arm64. The replay ran `go run ./difftest/encoding/hex/encoding/check.go` and `go run ./coverage/packages/encoding/hex/controls/Encoding/main.go`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

The independent reviewer checked that the pinned alternate Unicode format uses four uppercase digits and includes the unescaped rune exactly on the Latin-1 printable range. The kernel checks all 256 receivers against a literal hexadecimal alphabet. A same-width substitution such as U+004C for U+004B fails the new equality. The independent Go oracle uses FormatUint, and the control rejects printing soft hyphen. The comparison passed all 256 receivers.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=encoding/hex PACKAGE=encoding/hex SYMBOL=InvalidByteError.Error`. [Model](../../../../lean/GoLean/Encoding/Hex/Encoding.lean) · [Comparison](../../../../difftest/encoding/hex/encoding/check.go) · [Reviewer control](controls/Encoding/main.go)

Previous evidence digest `bb9fd891d602b1424c5e1619204541c6f57842565d7a7ca17d8eac127f1b2098`.

## Previous HOLLOW verdict

The pinned method converts its byte receiver to a rune and uses fmt’s alternate Unicode format. The model specializes formatting to the Latin-1 range. The kernel checks the inclusion and exclusion boundaries, and the differential tests all 256 byte receivers. The independent control includes space, DEL, nonbreaking space, inverted exclamation, soft hyphen and y-diaeresis. Treating soft hyphen as printable failed the boundary theorem.

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 256 exhaustive byte values. The independent controls passed via `go run ./coverage/packages/encoding/hex/controls/Encoding`. The Encode and AppendEncode claims assume disjoint source and destination storage.

## Independent re-review

The pinned Go 1.27.0 darwin/arm64 comparison and registered reviewer control passed. The registered theorems establish exact text at six boundaries and character count for all inputs. Replacing an untested uppercase code-point digit by a different same-width digit away from those six examples could satisfy both. The differential exhausts the byte domain, and the claim still needs a theorem fixing the string contents across that domain.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `65803bba0f93d527cda75db081a12960670042e1b856accdd3ab72a89339cf3c`.

Previous evidence digest `0cf7859e7ba5a37920fb4ba99eb7649baa03d44175f87ed0ba2d90f0aa6a7b44`.

# Independent review of `encoding/binary.littleEndian.String`

**Verdict: FAITHFUL**

## Current revalidation

The singleton result is the exact literal `LittleEndian`. The native fixture also checks the relevant formatting dispatch. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `0a981d130ddfc16fa35bddb5065ba35738cf103b3e99e8beff60ab1dbc17479d`

## Earlier revalidation

The independent review found the registered claim, proof and comparator inputs identical to the previous review. The comparison and control passed again on Go 1.27.0 darwin/arm64.

Previous evidence digest `abf528906883ce5ba6f1ccb26c7875f721a891308ba78e95183a5171d91084f0`.


## Earlier revalidation

The pinned Go 1.27.0 darwin/arm64 replay passed all six singleton method results and checked direct return strings alongside ordinary and Go-syntax formatting. The exact return equation remains supported.

Previous evidence digest `a04c14a07a06ae1a8ea93e6aabe4eb2788043bf645c5fa8fba62577ff2b1da9a`.


The pinned singleton receiver returns the literal `LittleEndian`. The registered theorem fixes those exact bytes. All six singleton Go and Lean comparisons passed on Go 1.27.0 darwin/arm64, including the registered native and model controls for quoted and Go-syntax formatting. [Model](../../../../lean/GoLean/Encoding/Binary/EndianNames.lean) · [Comparison](../../../../difftest/encoding/binary/endian-names/check.go) · [Reviewer control](../../../../coverage/review/encoding/binary/endian-names/main.go)

Previous reviewed evidence digest `b773571d6a650aee0f461364d3f5014377551c03eff1ff376a30a0d75eed72c9`.

Previous evidence digest `3b8895402055a035c5c3bcecd112b9084be081f34bcec6255bcf579d2536e115`.

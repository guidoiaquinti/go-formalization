# Independent review of `encoding/binary.encoder.uint64`

**Verdict: FAITHFUL**

## Current revalidation

The proof fixes the two-index 8-byte delegate view, offset commitment after successful delegation, and the unsigned word. The native control checks the delegate and original backing observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `f4c73cd4aca9a6df468f846929bae9451de3e0b382b0732a5ec36b02ab9a6a38`

The general equation fixes the read value or stored bytes for both byte orders, the saved cursor on failure, and the changes made through the scripted delegate’s alias. The comparison now includes the exact argument passed to the delegate. The replay passed 61,995 profiles per width and all 15 reviewer fixtures. The control rejects clearing the sign bit before unsigned delegation.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `dcd46d5b8027b11a401e1b30fb217f73a554e21877895685f3ca77afcf299e78`.

## Previous HOLLOW verdict

The bounds equation fixes slice failure before any call. The registry lacks an equation for the requested 8-byte two-index view, the successful operation and offset advance, or the state after a delegate panic. Advancing before a panicking delegate preserves the registered bounds equation. The native control checks that delegate mutations survive the panic and the offset remains unchanged.

On Go 1.27.0 darwin/arm64 the comparison and control passed 1,995 boundary profiles and 60,000 seeded profiles per width, plus five control fixtures per width. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../../difftest/encoding/binary/coder-word/check.go) · [Reviewer control](../../../../difftest/encoding/binary/coder-word/review/main.go)

Previous evidence digest `171e2d4a48610e22b74b95314fb17ca67c9509ae0d3a1ddf9c29e136b0a2f7f7`.

Previous evidence digest `68c087c5fabb5ea11e8dfb1b8754b1499eeefd8062d9db3c59a390153d55592c`.

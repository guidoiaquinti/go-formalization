# Independent review of `compress/lzw.Reader.Read`

**Verdict: FAITHFUL**

## Current revalidation

Independent review checked the added proofs and shared fixtures. The model behavior and registered claim for this declaration retain their prior scope. The integrated pinned target replay passed.

Evidence SHA-256: `27f106216b1eab215213aff21d74ce680d6f4182533898ecbbb5f17effc6376d`


## Current independent review

The general equations distinguish pending bytes, an empty buffer with a stored error, and either result of a fresh decode batch. The control reads two pairs with nil error before EOF, which detects checking the stored error too early. The replay covered 52,135 Read cases, including 1,135 boundaries and 17,000 per PCG pair (17, 0), (103, 0), and (2027, 0).

The registered comparison and reviewer control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderDecode.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)


The independent reviewer checked the source priority of buffered bytes, stored error and decode. The new equations establish the stored-error branch and both results of a decode batch. A terminal batch always has bytes or an error. The control returns two pairs of bytes with nil error before returning EOF, distinguishing an error-first implementation. The comparison passed 52,135 profiles, including 1,135 boundaries and 17,000 each from PCG seed pairs (17, 0), (103, 0), and (2027, 0), within the registered code-event scope.

The comparison and control passed on Go 1.27.0 darwin/arm64 via `make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.Read`. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderDecode.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

Previous evidence digest `aaeb9c2f5d069bd177c656f913098170a3da8c9f08acb548afc3ea8a8816e152`.

## Previous HOLLOW verdict

## Current independent review

The pending-output equation proves arbitrary copying and consumption when unread bytes are already present. The only registered equation for a call that enters decode is a fixed script. A model can return early instead of decoding on other empty-buffer inputs while satisfying the registered theorems. The comparison passed 1,135 boundaries and 17,000 cases each from PCG seed pairs (17, 0), (103, 0), and (2027, 0).

Replayed the registered comparison and control on Go 1.27.0 darwin/arm64. Both passed. [Model](../../../../lean/GoLean/Compress/Lzw/ReaderDecode.lean) · [Comparison](../../../../difftest/compress/lzw/reader-decode/check.go) · [Reviewer control](../../../../difftest/compress/lzw/flow-review/main.go)

## Earlier independent review

The pinned loop services pending output before a sticky error. The universal pending-state proof fixes the returned prefix, retained suffix and unchanged other modeled state. The independent witness performs two partial reads after decoding a forward reference and clear code, then observes EOF only after draining. Returning the stored error before serving pending data fails the kernel check. The documented post-Close conflict remains separate in [FINDINGS.md](../../../../FINDINGS.md).

The full exact comparison and independent overlay passed on Go 1.27.0 darwin/arm64. Native Go 1.27.0 direct package fixture. 1,135 deterministic boundary profiles and 17,000 per PCG seed (17,0), (103,0), (2027,0), 52,135 profiles.

```sh
make diff TARGET=compress/lzw PACKAGE=compress/lzw SYMBOL=Reader.Read
```

Previous evidence digest `9acb4f6d1bff587108b0705cb7b86f4e0283f3d6fd855be899354adcd20a2167`.

Previous evidence digest `c7f1dd5410657974df65f6ff6bd34d60e3aa7b6620d81bc51d568cb2ee2c215d`.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=compress/lzw`. The verdict applies to the recorded scope.

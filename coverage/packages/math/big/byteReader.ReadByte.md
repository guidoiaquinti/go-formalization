# Independent review of `math/big.byteReader.ReadByte`

**Verdict: FAITHFUL**

Inspected the pinned Go 1.27.0 adapter in `src/math/big/intconv.go`. Forwards one ReadRune call, returns the low byte of the rune, preserves a supplied error, and reports the exact Unicode diagnostic for non-single-byte results without an error. Lean represents errors by their observed messages. The same-package Go bridge additionally checks the exact callback counts and identity of supplied errors. The scoped kernel audit passed the registered theorems.

The pinned build and comparison passed 855 fixed and 60,000 sampled scalar, callback-size and error combinations on Darwin/arm64 with seeds 17, 2718 and 65537. I independently regenerated the printability table with pinned Go and obtained identical Lean source. The scope is deterministic nonnil ScanState callbacks, valid Unicode scalars, sizes zero through four, and the registered nil, EOF and sentinel error cases. Panic and concurrency are outside scope.

Four independent literal cases passed in both native and compiled Lean controls. The native fixture distinguishes two errors with the same text by identity and observes the callback order `R`, then `RU`. The literals distinguish a printable euro sign, a nonprintable line separator and size-one suppression of a diagnostic. A zero-byte mutant failed three outcomes, a diagnostic-over-error mutant failed one, an all-printable diagnostic mutant failed one and a dropped-unread-error mutant failed two.

```sh
(cd lean && lake build godiff-math-big-byte-reader)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/byte-reader/check.go
go run ./difftest/math/big/byte-reader/review/main.go
```

Evidence SHA-256: `cce68b99f9d0a25b90335819f2ecd2099a52750eb3ec32a077566e6b10a94dba`

I independently replayed 855 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `69993b5fdf10156e1ff63db0bf52117c6c6bf3a157c99ce76295a72e4c3a0785`.

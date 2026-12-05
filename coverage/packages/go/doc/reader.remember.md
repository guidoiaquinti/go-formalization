# Independent review of `go/doc.reader.remember`

**Verdict: FAITHFUL**

Evidence SHA-256: `65d080d56d2c4f1f525a1af721d757fb9d8e057b7f62634485a94acf0985c2b1`

Records the interface type identity under the exact byte string key, initializing a nil fixmap and preserving other map entries. Appends nil identities and duplicates, reuses available slice capacity with writes visible through aliases, and otherwise grows into a fresh backing allocation with the old visible prefix followed by the new identity. A nil reader panics.

The independent native control checked nil-map initialization, existing map identity, unrelated entries, and spare-capacity backing reuse with a raw-byte key. A pinned-Go source mutation replacing the existing bucket failed the backing and identity assertion. The exact allocator growth capacity remains a delegated runtime input.

Same-package Go 1.27.0 darwin/arm64 versus compiled Lean. Eight fixed cases and 60,000 randomized cases from PCG seeds 17, 2718 and 65537, stream 0. Covers nil receiver, nil map, missing key, stored nil slice, growth and spare capacity with offset, nil and duplicate identities, and arbitrary byte keys.

The model represents well-formed slice views in an abstract heap, with a fresh unused backing identity and sufficient growth capacity supplied by the delegated append runtime. Physical addresses, allocator failures and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/Remember.lean) · [Comparison](../../../../difftest/go/doc/remember/check.go) · [Reviewer control](../../../../difftest/go/doc/remember/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.remember
```

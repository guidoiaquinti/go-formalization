# Independent review of `encoding/gob.lookupTypeInfo`

**Verdict: FAITHFUL**

The pinned helper uses the initialization map whenever that map is non-nil, even on a missed entry or an explicitly nil entry. Otherwise it loads one published map and indexes with the same type identity. The two Lean theorems specify exact outputs for both choices over arbitrary projected keys and views, including absent entries. The scope covers local snapshots and pointer identity. Registration, concurrent publication and malformed atomic value types are outside scope. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L694-L714) · [Lean model](../../../../lean/GoLean/Encoding/Gob/LookupTypeInfo.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 16,900 deterministic comparisons in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=lookupTypeInfo`. The independent native control passed twelve additional comparisons. It checks empty-map priority, an explicitly nil initial entry, named and underlying type identities, a populated nil key, equal-ID distinct pointers, sequentially replaced published snapshots and a typed nil published map. The fixture restores saved package state at cleanup. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/lookup-type-info/review`. [Reviewer control](../../../../difftest/encoding/gob/lookup-type-info/review/main.go)

Falling back to the published map on an initial-map miss failed `gobLookupTypeInfo_initial`. Changing the key before a published lookup failed `gobLookupTypeInfo_published`. The independent control distinguishes both changes.

Evidence SHA-256: `0faeefba2ffff9bcd301d367112d7f43ed99e415667ef6a932353b3adae7ffec`

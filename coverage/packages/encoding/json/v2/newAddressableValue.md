# Independent review of `encoding/json/v2.newAddressableValue`

**Verdict: FAITHFUL**

The requested type identity was independently rechecked against pinned `reflect.New(t).Elem()`. The native overlay verifies that the returned type equals the input before projecting its catalog identity. The amended model and overlay passed all 61,952 type and flag combinations on darwin/arm64.

Evidence SHA-256: `6eece42975cd0840a5d4a46b41bf6d3df3602b6b4ee57ab5521a62561d784c0f`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2/arshal.go:503–505`. Returns a zero value of the exact requested type with the forced-address and addressable flags. The reviewed model and replay now exchange the exact type identity along with those three properties. Native tests independently check ordinary, slice and interface types.

The focused Lean build and all 61,952 direct matrix cases passed on pinned darwin/arm64. Eight independent Lean literal rows rejected eight alternate receipts, and native controls checked pointer method sets, exact diagnostics, cast mutation propagation and addressable zero values. Reflection identities and method sets are projected from the finite catalog. [Independent control](../../../../../difftest/encoding/json/v2/cast-metadata/review/main.go)

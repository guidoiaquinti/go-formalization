# Independent review of `reflect.rtype.In`

**Verdict: FAITHFUL**

The pinned source checks for a function descriptor before indexing its input slots. A valid index returns the original type descriptor at that slot. Negative and past-end indexes reach the runtime slice bounds check. Nonfunction receivers instead panic with a string that names the type, regardless of the index. The four Lean theorems establish those branches for arbitrary projected input identities and indexes. ABI descriptor layout, malformed descriptors and nil types are outside scope.

The exact author comparison covers 765 deterministic Go 1.27.0 profiles, with genuine named, generic, bound, unbound, fixed and variadic function types and nonfunction controls. The lead ran the exact differential on the integrated tree.

The independent Go control passed 15 cases. It distinguishes two named int types, a slice of named pointers, and the explicit receiver of an unbound pointer method. It checks the exact runtime.Error bounds diagnostics for zero and nonzero parameter counts and the distinct nonfunction string panic at both signed index limits. Substituting the first slot failed five controls. Using only the underlying integer kind failed four. Checking bounds first failed both nonfunction controls.

Run `make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.In` and `go run difftest/reflect/type-in/review/main.go`.

Evidence SHA-256: `95ece40d89be8ee1224f471e4612f7b7d401d518f80c1e3e56a3c7f243703fac`

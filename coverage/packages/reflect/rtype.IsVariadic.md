# Independent review of `reflect.rtype.IsVariadic`

**Verdict: FAITHFUL**

The pinned source first checks that the receiver is a function descriptor. The ABI helper then tests bit 15 of the packed output count. The two function theorems quantify over every output count below that bit and show that the result depends only on the variadic flag. The non-function theorem preserves the type display name in the exact panic. Descriptor layout and invalid descriptors are outside scope.

The scoped author comparison covers 465 genuine deterministic descriptors, including paired fixed and variadic signatures, named functions, method values, 15 return arities and seven non-function panic cases. The lead ran the exact differential on the integrated tree.

The independent Go control checks ten descriptors, including fixed signatures with a named or aliased slice input, a variadic named-slice element, nested function parameters and results, two functions with 127 outputs, and exact panics for a Unicode-named non-function and a pointer to a function. Replacing the result with a test for a slice-shaped final input failed three controls. Replacing the result with a test for nonzero output count also failed three controls.

Run `make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.IsVariadic` and `go run difftest/reflect/type-is-variadic/review/main.go`.

Evidence SHA-256: `5c37a3ff59611df7dd135472d9b2cf1c551b728b8e573a822d80af8b91cae8d5`

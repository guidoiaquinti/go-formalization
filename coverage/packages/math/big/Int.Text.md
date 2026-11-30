# Independent review of `math/big.Int.Text`

**Verdict: FAITHFUL**

Evidence SHA-256: `04e64812e9c9178ca740f0143f671f6638e66e102e580f04821d38e8f1b4ea13`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1c2adbc890fae85eb89b50c27feac78a527f4107702140c0d2a13d90f4d250a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aa8e581ca7aa97581b5b4b16aaae67dd36c8f9e0fe573a4635ff5cf4831612de`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `f0691a53768c926f6013a9126ac5ebd81efa363805556d432babc49e2883dba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e191594296740b2f90906b1a6be738f2071ca522f3a3dcf00801644d3845c3a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `532b47af846c3b9aeced979733b52e0a9dc6edcffab1e94ecc35ed68864a9c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7765c33807124270afc5827f7723361054e962ee63004e1d7f552809e37c8c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef668e084131c26ca5dcccf85256123ced831e19fb747277887fd8069149bb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09c99073c4ed890744c8d73b6fb32d8fdeb53373dd2db35f1402d4857ad51082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dffaf77fee1f10770c8c933a95f8bff96fbe6e7626164d3765f4a3ea6cf427a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf908c06c3a1bbc4abe833adf912b38a34df95da435e7e66a51355b7ad0adde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3afda8e909d6324772fd48877f7c937aa7b0d30a800fed49eee1f5bea1b5d1b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21582a8bbbe9a65dca365f5d191cca0778dab753472e4c04402bc4ddcf0ffcdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ade02b548afba6c9aff1e51a637e988795adf95743fd2c6e5f1bf0bf5db9c2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a01d7b89b98c3bd2d3346585c2f17c7db166ade2511ef56ccf5370feab817a4`.

Renders the signed integer in the supplied radix and returns the pinned nil marker for a nil receiver. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `4d4171358213996459e418968013c90cc7db12aef74dbde3750dd9e42931d069``

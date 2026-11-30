# Independent review of `math/big.Int.AppendText`

**Verdict: FAITHFUL**

Evidence SHA-256: `164e90192604ab3e7a14ad648ed50e3e09f38e566c5f92631c40604869219a43`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a1d17d1327b19ff8e08f5f6da02a596473dc4576e10f65d50d253d1fdecf6c6`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `595a9d9579e7cf647902e57165a12e574705067116b9770e35f518cd9279cafc`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `f66c57d8d0cdcd18d2acbd98818aedeafce21fb768253f30827441dafcc68561`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82b3a62b740565990fc8a57f7a89f89a5be9b3ef8f41fdb99ac28cb45964ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614965f88da95f22baf246d81a2446101fab73070a8ed994530922396a20deae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e9ec7877222cce76002cfc7c09b72d7f66189882061b37d75ee17b84cb3227`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fad0f204ab4c041ae8c557dcf4eba7fe81a3cfd215bb25f6218b460c0400bdde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83cdea78708c71d8ed838b895ce6c9be7347890e44b13654b781d0d47e62fdf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `655159e55e0d55f7eebd1091940b98664805d1e0d44622d3d9e322639a8dad5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b57ff57cca1c2997e4020344faa373e0e78d2a8fb88d53d9051766b15d02751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c145582563b10544d94ac9c1dc5cab6f603159d97885ba871456964a074e3be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4983a04387fcb0c926a69a09f6563f9437a824d295fe3fa024fa38f8619863d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f163f61d0d5d7e0ea76ae0fabdaa5551a960d920f012220cfb6ebb89fe77b694`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `920e730abdc4a17fa7e1bf7f71227b458c8aa0f006f6da54197e1beea471f438`.

Appends the decimal representation or nil marker with a nil error. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `3064d9627a9a44fc33470399c843527d03f2671174495783d8428f2632450ce0``

# Independent review of `cmd/compile/internal/ir.miniNode.Op`

**Verdict: FAITHFUL**

Evidence SHA-256: `480304305152538633f6b128879255d98a321dabf4be8149874eb56b8295f1a8`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `4e4154e44f2f12115b86ebf95f5236076c6b2abb2c04a0a9655e56bc461688af`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `1fd192df691679a92efb29a081e92078dd9190190afda5c9148d9cf53c2a33f3`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `dce011da485a13ee5279178aff901dfb7e2b6f2e76a512f2924105ce903e6e24`.

The accessor returns the stored op directly. Lean projects the op token; the same-package fixture calls Op before any updates.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `577156cd3299d748d484f96582cd5a30886a23fecab4e45d4273f0f8518a04ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e8a2a9190e6d364392d623afa5e57f3675db265cf33e63c0bc6c4bbfc649296`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91c74d79a6104021ffdcb97efef43350482ba426abdc514c61fb83b138ae9a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3ebeba9a4bf44134df005c850b07deaa7e09f4b16eac4cae6ba2e4d59265afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d212dab0a65505ee8302d473b5bf92bed7e5e47810524815d8794664cd164c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee5054f7398ffe5c526c41d3c5738ec42d10e646c5464ad290af5edcb4b7fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b828af81ea9d1ad66056efba1004da7567c5091a9bacf616ba137cae72943b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `638647ced24143cb66fc3a62707660e66dad57b3da863e4e86b08908cb0da39b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `736202e7ae4397a746d1681039970de49bb666cf1094550d76cc2dd98a11d85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df26801ef323a7d85d8d2b63b223f5709d7e85206fc380f739ecabb36e2f5de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46f2c218623de1eba660d014a3624ae924bc6a83c1df269e029e8dcecb279cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1991cf40c312a806ddd1d0f7aa80789ecc0109feae91f57adc3f91fbb4396eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0da12a4848f2f7c2cc575bd939fa730539a27bc2e510e45314816dc041e1500e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf2e5368b9d1f51f26ccae9151e16253a992a8208861de62c3571ac05d194d45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cd493d595c7e3626f287901da5b1be268cefba49fd4869cb9ac9ba8b671a20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e44a2ed2ab970c2ee49c84d991b91d7590d254d97b4f2e3554ad4cde8fbdfdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `870b23ff53dc321deaa152f4d77d642150618ecae6b24a8dc409708f530c7275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da0b647cd008b8cdb0decfbd14adb6bdfd5414a43f3c338df5df28a97494cf0`.

Returns the original operation identity. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `b2d2f93130e12f88c295c088e712875329a8e6cae0f14c600c395d2d82285d2f``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

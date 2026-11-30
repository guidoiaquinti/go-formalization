# Independent review of `cmd/compile/internal/ir.miniNode.Sym`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e3d5318b00825ae6c572c378c15aaae296c6e03de53aa8b14c5d315ec985267`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `dc2a656bcfc841d9e396484a8a00278982fb39ab4abce8baaec309de9c3023fc`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `274e8a68c6407cb713e47d8e514c0163e719981a33da851c8fddfb2aa39c80c6`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `e7ddd69ae0d61e8d3e4b8a6d5e5505afe8782db134bc9df626cc20804eebe498`.

The source returns a nil symbol pointer. Lean proves the result is absent and the Go overlay observes it for varied node metadata.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `9dbafef7af3cc9e5a5e6f391d6957d17bd2fd44fffe33a99b57c55bfe5b5532c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7527c655665497c08b8da34ef1a91459c77f8ccd4e4b0ca76eb34bbc53e2b24e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd0f776fe9e688f55e5fa2607e66d4bc1db7b5816fe9239c0562683e895eacb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dda2ccefb4337b07dd94b47779a2c3e415177eddf40700451c3805cedd4b2d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e5a5baad21e9df80e96872e69fad7018bacddc59a9ba210eb5ade93be7103f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b770abf296eeffdf0479e6bc34f42209637f965ea14f128b0bc07bf1a847941c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4668807c778f028c42a321ac3359e965c44bf02bd4fd15ab0a76fe2b122017`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb13d60b022203a14fb0f2abc3067e54fd55325b29ffe6e9dff87ca4f12a7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccdfc572b9e9b1aa6a77863e4621eb53390ba61fa9f1e9e2d827c6e49743bae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94329dc06e24050533e4a181b16356c1eb1e278c65f6307072f6931217d89c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c4e9162a15609d7053f6dc8836ef739609a6ef052a31d0f935c80973cd001e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99f502bb3892f9dbb054b3699e4aabd01c6d1fc3a4665cfae26b7b93e982e56c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7145d1fc9bf81de01174ab772b9c44a0a28f1daf2c067d15aa76210bbf6593f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9676a60ae384d09bd91b95edce95f5037572016927973a15ece9995b1bd53b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87937896d7dea18a2a17f717c37bd15904599f3c710810567fd72db79561ee35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f57a1c81c5308e83dd0778406af2f33765fdefb567e588b42deacac3fcefcdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f771231c74bc998a609b0081e3f59f508edb6fb851bbc9d7be0d3e24e5c82f94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6519ce894c720653e210df7430cad6ab86c8fc894382138d762ba5180e4cb45e`.

Returns a nil symbol pointer on the minimal node. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `457b3eb2916523aecaf58de3d093b2a8d24a0d0013610f76b10199168fc509e7``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `go/constant.makeComplex`

**Verdict: FAITHFUL**

The source checks the real operand for Unknown before evaluating the imaginary Kind. Unknown then nil produces Unknown, while nil then Unknown panics. Typed nil strings retain their concrete type and can be stored, and nested numeric components retain identity.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `9f300005151cb437dacb3a79b5273dbdd95ca935a6e15d824908bc3553906360`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `0b6d3bf8242d5b7eac82037b7ae6e0c460142ca84d59e7a9d53a05d23eb5bd9f`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a6a0f7c33b040de4141ec7ccc401061e60e6852cc9de12677d27a15218b84190`.

Go asks the real component for Kind before checking the imaginary component, and returns Unknown if either reports Unknown. Lean preserves that short circuit and the original component tags.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Ignoring an Unknown imaginary component failed a fixed fixture.

Previous fingerprint `f078ae4a54b7444398f50e7a474d602152555f4dea35c8802eddacb9465615d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc0862d111dba3f8a5bea633d0b32eccbcb65bb755b85a488e1ac05ded80d61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebfb744b216ec0442ae43a10013845334593f0103acbf54bc35f69e801b54aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bb29b2893cf2131c074a926e882263165028f2a1a9a5da5def474bfa4c0ee95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb7bf48d59e60553e58c1c8946191303983a496fc9599668104c9ead91b221f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3681493819fbe16632490bcc094ecbb5fc82f72c13a57a20e312cb3ec845ad7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c190d8f6c412be146a119ff5a40df0852618eb634c5847e44879fa6b9225e696`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973b153cf69baebde6c0718c773c0c98a7737a65cc377b9f3d40c83737b01e37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `425081202d25e17315412a03c54f52b61c88ef94dbcc5cbb2df5b2e5b0f01130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fecbaef09078e628102d706ed064c76db27df8058a3c04c902ed60da9fc9db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e48cb20797dc74dbf74f35d8452404b037c062ad7b765f5b9eb0184e48f75104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `567d5c6c7044b3006d61c2d8d05835dbb1877001a353e0cf01d43b519877c420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52996c709ff5ed8e583ec7450418b4c02f6843e056ebcbb3ab94f19282524d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cf2f43954f90937d062589a6252f1d1a3aee72de76de1e25ef40299e2f2c1a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed3ca1818e4a503626a4f57df1cbdc5ad2203162add43bcb960a139454e1d6a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53a3ebe3d2190e65b6583c98c41f44832b9701636bf97d82eeaeadbb8aec44a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f98c19c68befa93d015bf31689f4804f7a05afc031b4f7f9156db3618d93e1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1d201b85f37fc39e19fb0558129d6cb9ef7a4db4e2272994e638b0aef6146c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b1c32c93785bee215458977526df913f665a5f2f42ad634d3bcda622ee1df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d20376d4eff12c59c4472b19c3fd580188df146376e87742e82bf4aecb33b4b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6448a242e95ff6ffeae929c2cbd4e168e595c4de7ea6f615017549c5ab312d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d4ff3ac03273ce3423b124bdbb293d2ac81ef1fedd77edd709fdfbc3351f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeb015a085d0125efa34689be8b0eb8e6c0d56082366b6e761be3146ac091a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d342dfb9a5ea5d51f85e2e27e4786b9f06efba9feeb63476cf2451afdc1b9c29`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

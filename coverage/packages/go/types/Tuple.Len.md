# Independent review of `go/types.Tuple.Len`

**Verdict: FAITHFUL**

The source returns zero for a nil receiver and otherwise uses the variable slice length. A stored nil variable still contributes one to the count.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `39ea484de7c679509a7545053ce5c8b5e4688f3ad1eef86b4268cde03258111d`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `90390230af014727b7a3ab9effcd00653445d4a3177b9e6211654c612e8e7423`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f1ad34646c86b84f2b56852dc54af2aa5e06b13f78690d7ea086c06ffadbdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc1f77511727736d4601c11ef2d7b6bad655c8ee87e210e3ebfac2c5dfb8040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db35323de7520d2453b42206651b4e555239213ba4896a0914caaf533fc757c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7ccb0b9815090172d7e8eda86ed4f7ca499eb7027f02ab2ed3a0e4fa2c5b957`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26351b3999395a863d7fa552f64fd6af25dac61907e8b5cb9c82100b0255a358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02d7f0614c8d70be42fb6db8a702756fedb099dcfa0d29c4a3074c7d28cca147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c2cdd698f5ce1075ebe6a5928b2f3cdd357d4b84af433717e530f36f718960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a78afad117a8571725033b0b5fab311ef2db20659dfff93903655e3087c8a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98220228419e621541e3cb93548893b304b82a7c57a6ba1ec170ab91cb1c6aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a487eeabdf9850d8f13117a63f1bf53e56fe35a349370d7062d710bbfb986018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf774518db82f9f988d5f30f3512ae5a0c384b5a71c9ac65f7c87b6a0691fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f664fdaf5bb2fa135a3b6670d849239c4f515d130d5f44df6615840c72f60d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4febf4d26902a3a23574ab643f3572af9ee8d2cc61a3c89efe3368d31fd1cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae0038f5913cf1d3736e5dc44fbb5248fd8d65ed1b4fff2786f6765cb961ce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f59480d69e5db44656823fd5795351592411de71f324af5f0275afc0fd1a4a72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdbcd4f1359a59ce06957891395ba6fc53a94f09da3112bcac569522e2a9ac32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ee6848785ce44c04263273bce1cd82595fcfac23cec3d7755e1d3abf01b200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b69a848da0beb878aed38f610685e70f96c5a572cae7f61d293a725e7df7a71c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c3debe499241a60c20a1b64c8c832b3029c668546061e2a350a06c956ccdae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec227a15926b02d37dec08edf61d64e268444d7d7eb7cb1bbd205cfe3b86b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baaccdecfd40d6addcce18ddab98b580ec60b15a976bb04791d8f14422c48954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c867d25b0bad5ec03bb601763b7226a2bdc493576311b98e8803af63d296cf96`.

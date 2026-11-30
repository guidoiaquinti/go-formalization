# Independent review of `net/url.Error.Unwrap`

**Verdict: FAITHFUL**

Evidence SHA-256: `25fdf7fdba8fbc8aec12e3c79a830525450c72eb5e4f61b9ea5ded3e85c0fa1c`

The wrapper returns its immediate Err field and panics when dereferencing a nil receiver. Lean preserves the stored identity token, and the native check compares actual interfaces.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Unwrapping through the immediate error failed a control.

Previous fingerprint `092baaa2d58fef26899978720f6d284fbb3242fc84955a9692a019930e2565a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e180e88e79c1a5902618f916360e491aa8ff7cedcb23089ad09dc0a98e8e16dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e038604618c2d1e637df2adb6d3bb79693238869ed88dc114ff2e192355bf12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1b19b8ca5da7987ee7d162625c3dd24fa94733044114e66242e79da31ee5e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9481d4945b2e52873d64c488fd7af3a5254982aa6e64937c97ade729292465c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c02b23b69598cb92ee128727fb7312d9cd934b79aa59a31e5df92ef037ad353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dcbee42a10cd3f6ed245a7d0dafd314d7abb8967c2e3f510ba41ac904ce048c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c621f3522359bf86c8f51811017a84f6a71002abe68035a27518d84e3b979098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe4c2f21f71ff7bf51ceb1dfb00938be342322793fe0df1575d06e9fbf9045e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5464f0900add2751608aaff9cb7c4d8ba74293ed1e760b674e04a2c7ad809e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be3adda93e5adbc99923a137253a010f8ab9518406b0005a17931b07e363ed3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb6584fd70237abbada94b753214912949d0f0272c249f73c366811fe04477e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07af6296f88196f6ac0b9bc263470b74c1b21a8e1f12d4580393c65187cfa3a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aaf4287062834ef2f7372e4da8444e1a350c0f724e19791d8a6cd19866243ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a314792c822d410cda5ae28a86c3d8a5854e10c7312b4d7eb4fe13efc74cd8e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b1471db402c5fed3f1952aa1e58e88c73d2c4dd27f899e1e2f32ff685817443`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc418db001285a29f6b7b4c8fec7bcf7ad21cbe6ccc1399dec13f2391be3edbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f33643f5332ebbbe94d9c3e2757ebfdd842ebed0498da274c8e19069933a9f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c14c281c6ef10c9148b1756fcc07931ad713256abdebe5f04dfde772a14a6579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028f8a15c81417c2a2972b1dcf755f78991fdd3688751d53c1569ae1de004792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17d57be4f48414ea87d603b68cf74de70b40d5d90d312def4aee51b9324e8dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6a38dcd44ff25debc8f4b6c919cb2a66bf1ba8679917bb9f8c658524260a472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954441312c0c7b3add207f8d34eb7ad963482bff50ec5ba805fdc9f20c5ce1da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d335b73b2800a15632af58c04205a5909c8d98f981fac7cdc9a64663d8946a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2461d26ca5cf41749a8c500bc0343ddd74c51e9e9e18eece15dd795ce9e4e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3816ec8b967a32570ff37319931306dbad93e3e6e48180526b021052578f91af`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go returns the immediate stored error interface. A wrapper around another error remains the immediate result even when the nested error is reachable with errors.Is. Native tests verify typed nil and identity and the Lean model carries an abstract identity token.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

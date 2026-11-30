# Independent review of `encoding/json.MarshalerError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `dd43e3216ffed5b4c098bf3eca7cd0109fea13a2aeeccac6ade046524fb3e76f`

An empty source name defaults to MarshalJSON and type rendering precedes the nested Error call. The control rejects using the empty spelling and calling a panicking nested error when Type is absent.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `f363517cebad13fe3953a32b5c0f988a6c529cac896a9ffdeef36c0a7844a2d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58e2919f31a391a4c82d4e4c19b3f9fe3b7d5dd59d19d1d206c97f09645ec9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a93c24b03808bdd85b7d7ce1f135b75a2f29e491f16f2a555d859220c7e34326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e08c14a0c6cb31efba0d9a61ba79100dbe3181dcf13bd327126fb6cbbcc2383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef39eb872b3fec3311e236a0453d3671b1d5d25868dc67361da2aebf2d7011c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eec8f96b2012416bf80742b808e682446a306e15edf2c332e904ec3406a888d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3858a725154a8300160467f7ae3d93c671fccc42a6061b62adbb0364bfca6b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3b773474a25db131e3d50d951e7b98ca4f5f08de4526c028f22c4ea9a88da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4efd791f49042248a8a5d489ba3a4e6f844638389633b5fdff217f1fd398d544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc515429b6f65bc02e8ea19c89228d6a756fed30b01a205c1ed5c0f836a262c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4bf236b6d3edde6d9b2a468264ae61bb8a92f9580c35cbe1837d2316ef68af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95228a938f8235767e7485f6c0e4fa737b0c2cb4dcaf197025c1f914d0e77834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `087d19e55f1403047d8a075885f53d79c5c9a2b087652258e22c8f2dc939fa50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7589d56e2ef11542e4fd7c478c7aa7f15079464b6a9ad4eb4479546af7404664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76db9681d3739ec3af1da566e3e15992abb9e0e3ad66e443e2df3d9bc94e54c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a06f21b442138fc82e331cfb840bcf1e7bde9999afb13c0ae5f9368db82d1077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30fd6542df2fb276d11a7f4902b0f633bcb7d2d0ecf0eb2be68286e0ff28f21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e25ad5abea518d286161f7696fe0066f3d4ce504af89683758457f70b0c8ab3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `208a5a0f36dd3a553318857e91ef022b5e712446c0f92f9a8028b2ec9fa9a1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `610544ba73bb0c918c8d70b1b9993bcd393eaa331a124f12e2fa2e238712bd1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0c640bdf6cdd73af6b9d60a1ceb586fbbc9871255cf1879c79fcd80148cdbc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6341fe21b600686b8d88bad3ff6d0c9660e330364ced5e261cf69fe41307b718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d9692a6317c0318eb58d229e037e714f9825f990a1aabd475a09a6f8fbd481`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0644c78431f477ed12524f658cfa4f7cc717ef16da124eabc7061d7f9ad5d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0641922b0616ce1237d19751a18559df1a10c314174038440e31285ccc939ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9233d440dee0e5bc7a9bf6bb1eca2a151860cd2aba0631c45792577f017b6dd1`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method selects MarshalJSON when the stored source is empty and otherwise retains the source verbatim. It renders the type before invoking the nested Error method. The controls distinguish a nil type from a typed nil error that panics with the original token.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)

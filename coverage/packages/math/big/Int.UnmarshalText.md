# Independent review of `math/big.Int.UnmarshalText`

**Verdict: FAITHFUL**

The pinned method uses a string reader, base inference and a whole-input check. Failure after a numeric prefix retains the parsed receiver value. An invalid separator retains the old sign with the newly accumulated magnitude. A trailing newline appears escaped in the quoted failure.

Pinned Go 1.27.0 and compiled Lean agreed on 61,050 rows, with 1,050 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control checks five literal rows and rejects five wrong expectations across the three methods. The scoped kernel audit passed the registered theorems. Scope is bounded ASCII input, an initial signed int64 and a nonnil receiver. The differential compares the error message and decimal receiver value. [Independent control](../../../../difftest/math/big/int-read/review/main.go)

Run the control with `go run ./difftest/math/big/int-read/review`.

Evidence SHA-256: `82f5300ed7529e3cc839a157ef5143f5addd6d2f6acfea6d3cacdbb3fc546cf1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e246b79a182bdee3df82de7df2d7e5f08db7491ecd046f9ed84336b497c8d0d1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9a8997f68c010f0d43502d183bda7d343636fb83ef12a7263f6289e3e61ca2a2`.

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `740dcde78916c1b7e9d32ecdc45fb0d3cd261ce922507f74c44428e1065b63f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `945c723631596b3fcfebdba7b7940ea75d06fdf8650a193effe7ec8da656ec08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa500965e1ae1d06799af3c0be5da87fa85730ad47f8d41aa30a3afa0cae6c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f190144b1ca6ee99ee395d9ad4740bfdf8f7d2d1d932574eb0d89f2bc6542f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5243fd72069587f08c178a678676ab0188da42fee1366a9577804d9a6459e4ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01543fec27ca66b924d2226eb23c9fb0a8da4c6a8583a3982174d8bdef6cac29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `982a39ee7c17ccf9ade80af0076d54cba66307162da5d9c54eb591d3e4683527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0793d5e9fe657d1db752af215933b174ace23f2ebd74d0bfc7ff9f19c57cf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64774f6233f5d6977f13015c9713e9d3e66e734ff7d2fc27fbe8711ac8dc9d06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `add9ab3101d27b372b75bee953f39661313935f2d9584daeed42a19219648980`.

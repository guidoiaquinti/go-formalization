# Independent review of `math/big.Rat.Neg`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Copies the rational and toggles only the sign of a nonzero numerator. Zero remains nonnegative.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `942c835a533df4bb06ed8f0917f9d4b2ffbb6914dce1cf98ddace64e2332acd5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af56f47951af37b945f553277b58e62dbf8706cb82e0b78b16277bc7217cb861`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b97e3080ab18f21ae2171f4ac6d728f09c40785a337e413737384bf92389929`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `44202385dc9af5ab88de9bad174645ff8db352a29a9cbc4e8f5fac3796cd904c`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `441d8a3e973e5cb9ed9429710e413edee7cfc7131bf3c5612171ec700c8d1b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14426826f8fd18eb82c4686e4929ff828acee541e3e9a7c910aa4399c5d7be90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1c1e57106553df701c00365e82f43566de94bed74efd5fa025f4c224f6a06ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e665da372a9d150ad3ec60cb114815fdd963f4677af518057dcaeeb0e01a3cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a8f361683063d9069d8f9ef42b106577f879e788ad8ccfab62dbd28b030c672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a377c1ecca12e7760606b3792ea8c6c73673ee448f48ab57be0e834008b59a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291fcc15f44c5ded36b631d62615d5a9511a88c3d7c2e4515aab9dea37e36b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8e3479beb5983e1d3a10ac474395b702b02fd99eec35de9e5e5b4df1a360032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a62286094a834dcbfe781195d35d89d253f488d81c34a689057cdb6aa65d424`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e679d75c85d40e2656a21bdf459d4f8505cbc6d1da08050e21b14d8806e546f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed657d7114e3c761f79dfe5cbb1d947b357189544e282e2bb5283810086a1961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f1a23fa5e8eb6e699f7f3a424dd2996ecfec7bbd768b27f23cab3f3997ebfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00e688ded8b78381183ee441cf0df69acf2d68419280406a50816cb1b88aa9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a4e2582eb43a402ca2f43d9f4a277b15e82740ddeedbc25166df5703eb44217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2907d2b9fbd6615dd79ebbe97b5f108e2fd8420b6e99a34243b2bdc849fe0113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c16689952331fa04a55a1b61bf9f2393bc08c5cf1518b843ec14b8b5dde197c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1255dc07ff245f7c5674e181708051ae923788471c17349d4f2ad58e7122c40a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c7ac5d5a23b4b0f73582778844a02f759042e3800437a0879e226745de9708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2ca14db60825fe7884f33ce8321cb42e7c43fb1904fd4f954b44bacf50d704`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61baa6e474489b4cf9eaed12418d9539c31d7544e72eb2841cae34ec9c406fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5426dbaac1445f462bba48e559ffb6ed6d7ac12aac9d9d057a72e6b54881a03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08d3f8859adc8b9c579cb6d935b91c7fa7d044d992639719f8333a0c728b8bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f079496f4f7055c68371f708988cee73446a9976dad8c561d70c705beb70ff`.

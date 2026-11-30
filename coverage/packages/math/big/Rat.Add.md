# Independent review of `math/big.Rat.Add`

**Verdict: FAITHFUL**

Reviewed author tip `09487a4` against Go 1.27.0 `src/math/big/rat.go`. Combines cross-scaled numerators, multiplies effective denominators and reduces the result. The control detects returning the unreduced sum of one sixth and one third.

Pinned Go, the independent Euclidean-reduction oracle and Lean matched 600 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal rows passed. Together they rejected nine mutations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-arithmetic/review` after building `godiff-big-rat-arithmetic`.

Scope covers canonical nonnil rationals, including uninitialized zero and receiver/operand aliasing. Native checks result pointer identity, distinct operands, denominator initialization and the preflight division-by-zero panic. Limb and allocator implementation details are abstracted.

Evidence SHA-256: `00488f255b8afa762564c96bdc71f90d3eea696ef901b30578e97e2a6bee4b61`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3d22497a3e6cd3dd57a7ab5f575d0f79e4373d0d90ea31b69f92bee20736e144`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e8500ffce500786736578d52e7520b36e1d8010025c431d01bbf6930f3508ca2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be4856e87ed04a071e5678aa88285ebc5eb5b0ae606646e23eb2382b7e8aaee6`.

I independently replayed 600 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `63942a1b9869e757bddd064b0537c270c204de1b5f0fec2df8b081ef9fe06ed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1a860e6430038acfa158252af12de640bb89d2fce712c340c884b7061aafff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ed32b266a60906ce5944bdfa344ee3bd453a73ddd372c58a7c6878d7290d6fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d25db2dac9fe424b322507418562b39733fb45e926f11e296b199f1bee6713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e941ece9985bbec26d9b1e5be7a79c0840bc5ce86b6fef995c91cc220d96ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59d80c4444ecd91948155bbd9c7e392ec884280451741bdf6d1822e6d7c0b1e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730b079ad6b3c4b7933ef8cbe3169afa0f5b096d5d192a67bda02fd67865cbcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57acaff4a71d4117b21a03f2045c464936495c62f2023c8ea8d77b15620dab6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b240929a0fde96a8acaa9bd452acdd771ad3b623e42c2ab4e0ed153fbfa0296e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78a5fa8d2b4d29c979242f4cba36621979f94ffcd4edfd67b2e21b78abb64073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c543870d409f627a3f2f09fe44ed0c664e429f152bc6a98503215b01aeb099e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bced0b2c68bc1418c946a66d24a746d6774ea080042de449ea8b1750d81e2df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efdc0c45fcd5e7adef6e78232d2dbac0a804d910a62e8477b43aa8fb1c957a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384fc84363159ba6417d327ec2f73a0e1008e75765bd5e2464bcc12ec43e16af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96906ef3f2178483bc1fa1c9fadc1410ad3165d14b496c3fff6290c7a3d48940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce6908f6b8fedc4974161219e054ba43f5cc64311c7252a671cb6003d63ebf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3833ea0027b476b08e586be5ef641d5b44071d132a166257e2f9bfba21b5a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c513264945f9ed04975549aae989615919ff98e9abf5f34dd8013f361fc42e5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15eeded4d5c4c64e6c63a17f4ca10ab3aa1c43ac4629ade6f5c947e9d535e8a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10f1e295b9773becbac8901a57e9cd32ed400588602a3efcaabaec1221f75824`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b323dafa3ec4c555aa7a581ac00f1595eb26ab559855ee5d1559575c395659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e237aac8c4497ac2a5478d8ac3d491a36ba429f2e33198d8820d4b98336f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6da1e2967bb684d666009d44ce256ff707b2a6bb9be08a932939cade5cf47ab`.

# Independent review of `math/big.Int.AndNot`

**Verdict: FAITHFUL**

For each sign combination, the source implements conjunction with the complement of the second operand. The theorem proves self-and-not gives zero. Mixed-sign controls distinguish this operation from ordinary And and from reversing the operands.

The scope covers normalized nonnil signed magnitudes and feasible shifts and bit indices. The Lean model abstracts raw limbs and allocation behavior. Native verification checks receiver identity and separate operand preservation for successful writes, including aliased receiver profiles. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,584 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal controls passed across three native receiver profiles, alongside direct native checks of the applicable algebraic laws.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-bitwise/review
```

Evidence SHA-256: `e46097ff2ea62f1cde21c2ab079e12dcdfd3882e907f5662b61d1ec145ba92ce`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4649ed0b347af7a8f5610eb5e817a89fd0e1c811ac5510b9eb434ea4e9fe7eb2`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d2edb93eb65eee89e6208fbb18502f100ffddefbca75c83b01abd9abf8f1309a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `920c789e898db80c711a58354a32c5651022260bfc4d51d138be2db7c199f089`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f6b165f4f9ebe4134e0f26f628f946d203987b2e2f110896e4eb0d30ce88db7`.

I independently replayed 3,584 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `7cbb013a225d3f918b2b80bad157a888b6e4409e353568cc66344bcdedbbf9b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac59f20c4dbf794edee57ff90ddc8758cba606ce5d9d2d81bfc5b3c40d715afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4d4fb0b3bff49111f16e147a526e983c9432182f72dfff2d9325cc0df0ab5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e0772544a5b4a29c42cd30baeb1c974b2c0abf6886279c5e194cfe21ca38fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9acbf9276fe07a05d1a6aa8a9a1f81445ea5293a3f0d22689d3fd0cc32bcc678`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db8843a2ec758b02f1e5358f8aae5203759038d6ea3237d857a79637e8413c3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c93c05eb8e5ca810177c5e3f312858287bddc5353a171d2ae12640370359ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4ceebc3bbcd75c259ed6b6abf1d4a85606db5867f523ac67e072c5954a5208a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f40445ab97ca4ed74d19893116552895cb5b012a5ea54eb687f514bb3acb3a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e63f046fd9cc301360e9e9f789c4df789fd573b8619ece14c97a848600b544e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3674dfde3fe76db6d811d41da35ec336eb41c2fec05a9dedc4826028c938e86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec60608c716a86d00aa67ab528e32440e8392bfe7f56ef60993262723cf906a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f95d32612278dc85aee6aef41ab2c0f7c171a34af9d01bd0413dd95818a892d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `367be77adf10d68a1f4efb1aaa33487c0646797bcd403822b435f09c59db40fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef7de0a58367c996b51a81c43c29c48883627fce7dcdb7f8e7ebd60b1e75721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fdbef9cb06c3724b4993b0a67911bf57e63c538c6e12a6313faa1b084d5861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee3cadcc52f350aa19027a306bbc5bc754e6e238dfdb32f93ac95a6144a4997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d792e0ba199dc0a206eec152e3aa58d172e8116ebdffbf424df674d279f7e716`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29a00f390e49ba14409e5b4dd7e906168a90022ab87d853337f5e7f4f548f540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `392478164c52fc95b95f950cc15195701f18ea2f5fdb5dc055a5173f22ae09e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44292f3ef62c08ae9dacd34eeae98c0c581ea26a07f68d38425cddeace25cf54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c63576b8770840a49ed46e3e5b64ece1c4bbc0bafe299f80f43f6280f77f040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0bd4c63581b667ae767c6b4c4a3acaf0c6d096c9117cdfab25204513ce9b98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9bf552c05bcc700b00b0e4f2ab07923ebb35a9c958516020fadcc6049ffa1f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b065d709057527ff6288197e1f6948b4deda955ff3ead362e484e830efa529`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02a7798927952421954d134203312ffb7d364cf45c63abae84add9168c06b01`.

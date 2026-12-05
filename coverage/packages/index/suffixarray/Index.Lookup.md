# Independent review of `index/suffixarray.Index.Lookup`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof composes the matching window with a signed-limit prefix of its visible offsets and native-width conversion. It covers the empty result and receiver guards. Reversing the result after reading the offsets failed the general proof.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 65,772 rows using seeds 17, 2718, and 65537. All six independent controls passed. Well-formed complete sorted suffix indices in either representation, zero index, and nil receiver fault or short-circuit. Raw bytes with feasible sizes. Concurrency, corrupted suffix indices and allocator failures are outside scope. The proof composes the matching view with a signed-limit prefix of its visible offsets. Concrete result allocation and alias isolation are tested natively.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Lookup.lean) · [Comparison](../../../../difftest/index/suffixarray/lookup/check.go)

Evidence SHA-256: `5d729a3da7eb3864045fb474556efd86dc4059a91c26d278689d58d3b1b8f897`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97c85949294903ba02452601a754bd1f223309c4c9a245fb05d6c6de1062f8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e0463f52e12326d6a40b5438d48081836373788221abd64682ad03192078f42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d153689786880be946505b4ea81015c042176939f3dd5cf97dd0a058ede7373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b8c63322cb67420bf2c0785e6ab5b99abd29e8b37f83067bc1174e1ec9bed2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88a4f01b1270014322277b18721c033dac8deb144b741ab0108ed42411ea84f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00445909ef8b768dd6e6e7f2d5f99e11ceb38215ef6bbd95217fb595a98da0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7d801089e0d0ac3fd7623a89d431276711fdc3d2e4e74b35e312f9fd4e79b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51e98653fc5fb683f016e2020f75a69e27f08f0974a5d3937718b43d334980d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395ad639f69420083fe164856f6d973237d84ea55f2dce2654c6f361dd280b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2e37ad80977a1e7318cbf62acd8a166bd7088e0a819f2338a982535cef48fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a66cea288d8a2e6a2e7fcf651663c151c30d5c628367531ecca1d09bf09d0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e9f7265bf449cd975861ed76130529f515dafbff18dd06aa9a5094c3a4afc36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83844854237fbab2d6c697c90b5cefd2ef7aa44dc5245bb2496fb25e246eb420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67853c7ec841571ed3eec4d3780e2ab494a81cd1f89061cf4b6e31aa795f4161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17c661ec68fb7810b6e235791297c5c4f81fddbefab51c2a18490cf8ac6d48c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64fed5fee83789dd7a1baffbf94c58233c6dec0de585942eb2ee8f36ea4967a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8408259530c36cdd8c8a7df863af13490ea11cc27a9790c71caa35e700b38b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9ba8dea1e19afc97b8e86022f97259afb653ada0abd3c3b25d9520ad5377a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e4c27d77556908451c81e9f649472159b1644e9ff51d9a8a09bd95e58549b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efd0e0008d980cfa10bbf3614a096a9e864877ead3ce57272b491d0603941e2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `899d70a8aa77525d04f08c8de1c0b4aa6c9890edef8e7db08b9b3069e5a4981e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba39d2b0a5168d8f32a082dfe6246353013685f34aaf01160e91570fd145649c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e16ed9a54d0026b2b5dcf31d3190badf40c519d43c4ff023d17e001c95ee9e92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baeaf6f3fb36f1c8a75a11f4eb0fa30d131a15b1aa862e61e1851edbde170937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35675c3e58d005005ef7a1566ad3b7e00e32111fbfce8848752d5bea20bef302`.

I checked the pinned Go 1.27.0 lookup code against the compiled Lean model and exact native overlay. The public method returns nil for empty needles, misses and a zero limit. A positive limit truncates to the first suffix-order matches, while a negative limit retains all. The output is an independent copy.

I ran `go run ./difftest/index/suffixarray/lookup/review` on darwin/arm64. Six independent literal rows matched pinned Go and compiled Lean. The controls distinguish re-sorting returned positions, clipping the private view capacity, ignoring a positive limit, and dereferencing a nil receiver before the zero-limit guard. The author replay passed 5,772 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/lookup/review/main.go)

The scope covers correctly formed suffix arrays in both internal offset widths, raw bytes and signed limits, plus the nil and zero index cases. Invalid manually corrupted tables are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Positive limits truncate results in suffix-array order. Empty queries and zero limits short-circuit before receiver access. The reviewer witnesses detect sorting, ignoring the limit and dereferencing the receiver eagerly. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,772 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2c9f5baefa4e569600a871f138fcfc49b6711432abe6d34651641d80bae61518`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

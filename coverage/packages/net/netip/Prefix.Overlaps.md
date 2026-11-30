# Independent review of `net/netip.Prefix.Overlaps`

**Verdict: FAITHFUL**

Evidence SHA-256: `3e05194b06e91c3c65960444ed2e5d1dcccbd210dd618db8bfd21cc0998d6f3d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8caecb74b336a6aa3e3d188f5433b9b1a4d1115ecd5f243c6e51403e347aea24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9eb5206704826b24a8b6366fa248800d32db95b3b00413bcac0b21bd921187a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca55ab035f329569114c29d7d459bb6540622a58ceef896dade7f05f53fd6660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1c1e14681190cdef3a359c93a322aaf51fb98b05b82d1a3ebde46f186f876a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a98bc59447309da66590a7128b0d3fd8e6e0f03e70e79c6080bc2fce0de49a3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909d113ff48adf1d426e833aa1a09f85f654c167224a7bea823b8242c6ac9d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43cb3599b4ab91d27fcf13352b983736c693606b45d16903b1f24b635507d6fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d909483e310911bc5d0f71013587927b9c3c4e370a73f9c893128a7c732246c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8995259bd530ce9818c5401d805b9122cc214ff53a12b63b29dc8db6de765f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c264d2394b4464ca3045ea9e8249aa4a6fa9e87eeb2545f41df87f981c50b4d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e6f8427a4cac7df4e1294b9c2ef639b58d00440bb84b82893bd2677ae29507`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18a555e411db8b708927907bdc4e1c31dee75ada13bc324619709fd216bd6a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a057009d892211224fa49b6fec9f458a8d3b9ee0fd701134b638e36c412adce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f579d0fc449f96f4b084c4a73e5d1c6feb876c05b2aa919002e2735620e2019e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a80baed90842ad2a6d0ca08cf2ee8db311d0a3e74e0bc309cb7fe53c8b7badb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d266f7e08e7531b64783a896814e1999544a9023983215a7a59227f9e8c0ec5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce4195ce91d09293194b2f1cd9a9984a10fb5e8c9e1421c3b611b9289275816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0b630d2329fa0920d944bdfdef16e529ab0c813a3db0d0928709129d28aaf13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35150a85d35bc327f5765e8a9d30333e2c8b84bd2cd5a2eb9463ea5cac719cd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b35dc3b5b375d191f1320fb4122ee28fb6a158bd7f4a898f0d584175104a6b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c7f90671fbeb1e96ae1ecf61600047027a5be3c026108e65165b7e49ebf4d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61fc7435413a85ecbfa53d49fdd43df8646785c5cb20c36be836432bea5573f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b83134b4956b202fae8eb47ad8f33001c4ba838b1e4180720524988c20ec389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `612e83307b2437d4eb0eb56f5d4d19820df457f2434378fe73d9dda4702ecae0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633eb4db768a17d9ec19fd28ac3337ca8db86eaa0c3ce41ce57460192a739546`.

I traced the pinned Go 1.27.0 method, Lean model and private overlay. Two valid prefixes of the same family overlap when the bits of the shorter prefix agree. Either input may retain host bits.

I ran `go run ./difftest/net/netip/prefix-ops/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. Four mutation witnesses distinguish omitting the unmasked comparison tiebreak, conflating mapped IPv6 with IPv4, equating invalid with the zero Prefix, and accepting zoned candidates. The author replay matched 6,480 boundaries and 60,000 samples at seeds 17, 2718 and 65537, with a per-bit native oracle. [Reviewer control](../../../../difftest/net/netip/prefix-ops/review/main.go)

The modeled states are reachable address and Prefix values and sequential calls.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source rejects invalid and mixed families, then compares masks at the shorter length. The control distinguishes mapped IPv6 from IPv4 and accepts unnormalized same-family inputs with a shared network. The differential replay agreed on 6,480 fixed geometry and boundary rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5be4779ffad982ec1b023b26af8b558eaa51cefd34fa2a92785d12a53671ccc0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

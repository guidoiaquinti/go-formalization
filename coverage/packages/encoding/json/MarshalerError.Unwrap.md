# Independent review of `encoding/json.MarshalerError.Unwrap`

**Verdict: FAITHFUL**

Evidence SHA-256: `d1a16c245a2683cd7d0606e021361cabe3cb9f7e11095b01967f751f79f8ca02`

The native control compares the exact stored error interface and rejects substituting nil for an existing value. The nested Error callback is not invoked.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `164c6b3c9924b28da85e3a2edf9b31eced6d92075046f0f3fcb9c5bfc67623c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00b85e65ab545ab7679c94cafa0a1097eebcbae4a1e8da263da957c7c54f376e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184f04030569c0b56587b383c68e7cf7d53e4e8e7d37576ff187963c056e316e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fefcbe44535eebe2723167de76b9cad8c4c459d2e10af625976a196692c95f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48fa28ce66d0417a17f001dc2cc65ec43e5059439307f7231bddbea1509acdf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21e656d6f42ba0712722e3dcd87ef11f34c707213e9071b006d7d2dd77696326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28285a9c7843b485a80fdb76ff1014d9d816fec9eaf614abb85f6fcb1966adef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1887c677e22653d60a778b2701b1dd95b99d2d319d90a31ccbd381af4ed9847b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b120d0c135d16dbf044b6fdd1ef9034fbb77004de4053ef735a60f38147dac9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4ea0effad628f87a6a4c01db2c3b5556e2a14ed0591341db2b6150cd03535bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4184a64cd8201e6136078076e96a370fe8b37dea16325559ba3675ebab83da85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac73521935fd434bed8d6505e87682c83b95f2d708eb10bb9cd882060f070b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d34b1c9d89ba30be7eb76259ffd7d7ee7399d03d3c6ad9f51ebeb9a133537e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ce20f39c6fb1a81dadded2a99aace3265c7b2086309df62214d5ea48040750c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b54db80d9c8c70276330abc1da808636d189576e938745af2fddae6c64549b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb7bea91cbb0d2226ce185078163f2a6a0a20dd64b1d6fe79c2272911783f50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f83c469cb95c916da7ec87155e7d5f9dab34bf927190211d97ceac653fb6f010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c46dea2a4220546963c12752ba18df27513eac5bf002631e32549800e24009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04c8b6fd7a0918b26d8dac942157224d2ff0e0239123c1f4e2b2497311aefb10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ba36dfa6d95e9a42d4c3d7934170085ca7a12f68dd07b965b17c603c07c69b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6eb1c9c10f7b91c406844c04009ac2f3ba2fb18433320187dc68b5efc3c2c2e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27579bbea64ecd7c89b85d0c10838c8eb5f712a7f7cfe5de4489fe9371683a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7c68a91d1ebe5de0166504b6331bb02ede1349af65636380b846ae7bb9d760f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4136ce95da8b0396f4ba6f41e3b9586b36be693387c6e15fc0233045d68c7fa2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18398fddcfea06477a18bf579e928d5b84fd2353bfc59e76727d397ae2a5dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `990edb63e3320015d45b2fd5fec099241d2d300f01acf170fc892f11a468003e`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method returns the stored error interface without invoking Error. Go checks identity for a live nested pointer and a typed nil. Lean carries an abstract identity token.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)

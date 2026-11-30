# Independent review of `net/netip.Addr.hasZone`

**Verdict: FAITHFUL**

Evidence SHA-256: `e4b4a3fe21702310cc8ceaec1f3c2a3b985c717e3c7e44d8ddb04655117e33f5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdc0cfdad2d1455c563290535b0be9f80409accda202c89b98e1d61641113f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6c6317f13f0f5280545c7b8d42bffef3d93ec1bd02b4a9120737c30d0d9580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a3973fd0dc18d6b2ed5b67b984dd6b60d895b2ede9b59e76e0d47373ac11362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80044d39e6ce5310719eb12eb3a3ada169438699c1b98dcefe668df7127a261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c3bb70e6aa87deb9e000065454ccceb8c01f8fad4f125b8ce61abe135138e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d1d8e14c37712ecb120323f623d2e4b96a27f6b1ebe2615e94da49fe327177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e605f9b037c12b0406bb805bff284869c4504a41e870dd4d8cd1ac46c70767b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26809e6f8589d3d616fd52dcb94e39137ba9f3194e5245964fd70fdafe03d831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d620c8ea5c6305b3ab237b88871ff25fcbdbb1f829864b61bb54e82279c6417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999f12298f65acf73cd51b21cf7a414391a663d6eebb6ba44693b49250d29dd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa061fe58cffbe73f81c1bc4a9b57465a6eabefe6c62d831c457c0e2be74c38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2bf4066e0dd62a0914a1446e96aaa117c4bf3a7d9d0f07e54dac8607265f669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f91cf329143945cd309f4cdae010f2bc140d7df4d6e3e6b2269e4beb927a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aac309d766d6efbdd509a28f5f3b7ebe1044d5e567ac61f4cfd935081c1feb3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77e6911ea2b51f7f44123c1533bff7ddcee075de402b84a686a4c5563122e4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a89f4619406030f23a51f08a900784c4a6855e3898d98293b37891617e7dadc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67bf4e7361c475a4230bb20ca4f24ba5f74b3bf628c4d796b63f4f1f9199905b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac0d26cb8ca0bee2630f39ac5b53ab9416b3ce42044644eaf51e7adc801eb3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cea71fc6ae2a28cc756c6a9ad4ff8b92bc1f83bb5364132c3b6b1ecd5966ca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e650e9b4bf3be9d3d0eddf6ae239c0d614aeccc16cf713d833da0b529ccb6de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42e82742a893be2f7277a857083f391f6da6e6488490c44188726169f11ddfb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e689e9a7610a1960f97a447a903b3502361020912ee819efdb5d0071ffc092b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba63b6ab565562bf58ddf8aec9d0cc9a605a0d1c647d30af7abcab3f5a3a4c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890754508ff7bcb9738b88a732eaecc6ba314e56c17886fa79672bffe349ee59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ee830125e664a9f2f46061426b0ba10995af183463861cc0c76cdd26f4d91d4`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. A zone is present only for an IPv6 address with the zoned detail. The test includes arbitrary raw zone bytes.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source distinguishes the three unzoned detail handles from zoned IPv6. The control includes both nonempty raw zone bytes and a bare IPv6 receiver. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `fa74da0392343a1f0a4cca18eb48fa44cd798bf53e9520d5b2a840a01cf0381f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `go/types.Basic.Name`

**Verdict: FAITHFUL**

Reviewed author commit `e0067b2` against Go 1.27.0 `src/go/types/basic.go` and the Basic arm of `typestring.go`. Returns the exact stored bytes and faults on a nil receiver. The fixtures include a zero-value name and malformed UTF-8.

Pinned native and Lean matched 576 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal fixtures matched both. The control detected discarding the name and returning an empty string in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/basic-fields/review` after building `godiff-go-types-basic-fields`.

Lean abstracts the Basic pointer as an identity token. Native comparison tests the concrete pointer in the initialized unsafe scope and signed native-width fields.

Evidence SHA-256: `0d976ea4be051a96c600da7f27e7b8fa888d4b41ee4a166a85a18616dbbb85ac`

The current Go 1.27.0 darwin/arm64 replay passed 60,576 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed with rejection counts [4, 3, 4, 1, 1]. The overlay initializes the private fields directly and distinguishes a nil dereference from an interface containing a typed nil pointer.

Previous fingerprint `599897a8db5cdcc269bed27b297eb9b093c39903046da599e3f1b0fa4240d6bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada1a11a3ef44b8a31cb3bfd8daef5bb238356d0e11914e70e08793e2fcac54e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56be4f85d7c3bbf0a1f2c0696ae6bb23cf718358dc0bcdf690d76078d9402446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93b84e83c0652479c80725ea91240d291c7ff6712c10cef58bdb6b549f2f487`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `977c90bd20491dc9f09fdf08450d78f9390f119dfbfb3cb123d18d5857b86d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ce0199e638d597a490e8a8a3f44c93520678291f31194a6257f7b89e530c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c50113c233ac605fe0aaebd9bc6867f34fcd86f6bc46ac7c557ac3108c150d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906185779dcb7f3e00c8803fb7217e41480bc187ac5069a851cf36de1780942e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888ea5876edb8847e2c79b897d80c61b83816b9aaea7b206993933a53cea7e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f97b7bbcfc852e1761d303436015596806143940acde35505e0889b21d8ce59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30f592026bd992c611e745f39ffddce57a4a58855e1933f32008fb67843b4441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350d1b8994228aa45ec4c755241097f37f16fe682e117a2924e50a25b75d0be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2a2f197dbfcbd524644f9e3a19752328a4094ee7392ea101a5668bf06a115e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8085a28c8c4b23106418de736b4f236c40e9e678d8840b39cba45d8f9c94abbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a831c6a668a83727c346bda6c584107d439195eaeeff0389a9d32f3694e104a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b392585a880779eef3974cf5c035b427a7291166f6ece216860534a2e3281db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfaabaeae12f57f2c697320e4e20e393b606cba817c907e08bda4cfe85bd96f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01329f965344fb80a0135cc8aef7ade914075849e408a7ecd017c041714b80a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f29e06ab4e5d71076e17a655fbb4161dca93819d06f44fb4e3dc8dcf28dac353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96fbde5c1189a5ed2a6be090160cf63cc0fa41ee8ab16ec8b7f4289a21c961ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb75ed0ffc07b10975ce40cbca39cb23ca87b63914342da9d93093401786cca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2b87f8173d67bf66130da469931e3629486cd7fe68368a9715f8d8232aa115`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f875e5425c3afd92ed09567c592451feff863559989d289f3f6737a799199a13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e80f665ee5a615ee10b898d7a92a484e5eadcdafcc69b00a7b2c1c7dd35fd446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `177bb6699859bd5b7ab2dea1ac0822d034f004ffd2a934713dc2831967f44458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea90d96dd4e981d22aeedb2f5f1f558739bca572fee51681c5db417fd1203a0c`.

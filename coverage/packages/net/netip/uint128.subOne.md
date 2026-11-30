# Independent review of `net/netip.uint128.subOne`

**Verdict: FAITHFUL**

Evidence SHA-256: `5044df6c4391444d925052e501d045dc5e2bcdc531945b57255cc57a584e8c79`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bca86515c4bc68307311a053c9eb6c65bbc26ef4ce1ea7ceffa53c98f68ed59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f2c0a427994985d08c78a10dfe656754928d2985ba20436187abd1e6bf11311`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1415810aa3bf76abf248d37be8f95344afaa16652af27b832691cb99383922c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc1cc0120a44d4f7dc2f405818617bae6d4f3ea11bb894de5ba82d77d57dfeac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2b0f0f00d9d5cf6f3627a3486861dbf7f29b58f970b9f078b59e1fb42a1b45e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4962c59e1ca255fbb7ac9bd337b0a39e111217c75b2049dc3702b1ca550286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a4a98a9c7ed68e2658e0ee6a30df65fb74babc8a9a7f3915c67b05c98e44b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa12f4efad2223e1f2b136e9da56a6a6acefc63e9096be6e39c3c4b70eede243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402279759c50e4361123a5634dfa61cc22f3da5058668160269402e98e82e812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649d86914880cf0cb8b4ce4c077deab6f1f8abaa207dd46c7fe02acdeaeeb811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `becea5cc5e6cac2ab2cb14b80caa8a219bf648fbd3222ff7d76f96a0e54033d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a3d55a08ab4f212483165ca197e6180305d0a634710ce51c29845c42d98bcfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ff9da54aa87d7cba2092f65df0b804ce0503a88f2a63ea982e80975abb91a96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839892629fd627de1db01b417a1a9a3f95c207547e48d73159063bc79d8f0eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6c0774adfa76d2a0bfde9975b0158d78e3a577b8be630e7a01795d060b0b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c7d0f3ba20659de985348fea48d4ee4aa9ff76d50fa13a0dab6a96c33b7fb30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29d7618302ed6ddf37dc20ed6094fafd44fecd8566838132660f255b4d038ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6678db7efee68251e8318ae09ed30775bf5ca5e5457a8ebadf322201f4b78b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252f197a21847e65ee1f67558e0b976d7935ee6cb981d1c2b4530fbff4809151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3326ea9b98898ffd8e603d030a05cc91dc143005d0ebbcf437eef42f5a7a89aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf73115a9b6469a6eaedf7a95f372951896f203bf91fd456a36019d4ac63b660`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c199c1ac7a828ff62fdc93dabb20b7e5d9be31b95910653f6043679e047708e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d2981b91c6311904930b4075ba065a8fca26272854ef479ad6063873b349ef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `511872d7c5009906597531df6103c28bb74ce4b44c7f1a7fec4b2b3963070f97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ef3d67db1927a5930a7a82856ea7972cfc8bf3f5d4454fe0c10bc1852261118`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. A zero low limb wraps to all ones and borrows from the high limb. The literal high-one low-zero case rejects subtracting only from the low limb.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. A zero low limb borrows from the high limb and wraps the low limb. Ignoring the borrow failed the control with input limbs one and zero. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e338bcbc09df44b5090eccb128c8e83b73bb6f854fdb2a32cf3afe2682e1e602`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

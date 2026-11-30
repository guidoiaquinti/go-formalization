# Independent review of `math/big.Int.SetString`

**Verdict: FAITHFUL**

The complete hex string with prefix separator succeeds and partial scans fail. Accepting any scanned prefix changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the comparison oracle on 2,480 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all five registered theorem pairs. Eight independently derived literal fixtures passed against the pinned package and Lean. A temporary fault build failed as described above, and the restored driver passed again.

The recorded domain is ordinary integral grammar with valid bases 0 or 2 through 62, raw byte strings of at most 81 bytes and strings.Reader behavior. The native comparison checks result values and the indicated stream suffix, plus receiver identity on successful methods. Fractional scanning, custom reader failures, invalid bases and post-error receiver state are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-parse/review
```
Evidence SHA-256: `2eaa5067b0bf15984750ff30d60284e5a30dc0bc70d957db41f2be15b2414282`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `066aa609f6ccb1233c1f214dab81e573c207f154272227d41b09c2bfd59510bd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1c7601af7e144f5e1b33112129b86f37ec784d75a2633f29d68b256b3a2b67d`.

I independently replayed 2,480 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `6214d876acfc314bcd0e432b589e0338df04b073d67b514f8eeff5c28ce3544b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6afdd385b643f52ec868fab78d12480bdc80de563fe5e5c791365890e07fcec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbba9099ae589a62bc88176856d232b9f1bccc5daa094b95db90c110ead848f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7d3276e3bb299586c29f923cb406c0799e7db920af6abedea2b433e5e1bca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8032f72fdad6ed4edbda8f6097190c768a72a7bacf1d1075f3e5208f2b3224f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe62b1e139cbd6487dfb4bdaf7808be6b5bba7469ea24d9efe2cb9bc37d77d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337cf817b2631d3a02c81f5ca027a08a36e45791c7102e466c65c6a549926fdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471bb379538ecc7536499bcd1d30c866f0cd4f439319272e0ddb3f1de726d645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1065039ab14b40be25b96356fbee9dde0edbb9d8de48e9a1c3477d7d5d54042f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b3e36288b4f2287ada6e1ed4e585e21a0ec73673f36618b37ff713c9b147646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f2918561221e350731168445446822f15cfa1ef7f8e3e335f6db627d58c452`.

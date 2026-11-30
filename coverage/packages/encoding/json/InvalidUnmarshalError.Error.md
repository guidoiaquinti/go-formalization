# Independent review of `encoding/json.InvalidUnmarshalError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `628282fc16e6a0b2f6299ef869ff83ed3d4a9ff747d4c9cdcbb6cebebbbae3f9`

The method distinguishes a missing type, a non-pointer type, and a pointer type. The control rejects using the non-pointer diagnostic for a pointer.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `8b2fbdb7f75ed1c3e24c8375f2c8be36e5519feba41ce687fae5c311375453fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35342606c272bb5b8f1f0f80498aedae710325aee27f69cd4777e73387e76d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02b00d54c32ff01035008954b7c6c59806a478424d9264994f2c039d6c51022d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720d1cb12813852ab2959f9469d37e55486395d44280b76340810d74151364f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70dfab44f32cd6b0ce51f277e45ccb4d819e031f76b3dd9559e6486e2cd78649`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f11d997b727c48ea4bd043e4dfc030e3c221217960ac9e3663f871f18a610067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `738a81c5769ccad20d79a1d2860bf2bf7be83973c4e121640c85b8ce99d23708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df1bdf6e11283ce75bf72d6187268624f12f14953e8dcade9628fc375c769e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b225b117b198339047c45444369566badb59ab17d3ca7c4ee3fda076ff439b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f7cd9b28dfa8b582fd2b52a16913187d3b5c1297e226bd88e6fe187bb50045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67bf45440d58a809c028209d7e18616a88ee636a078e43a1abcfd5ee0322cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb40234c6e0530f7ae8c76aee6cbd67e3cba4dfd9d74bbd614556b4f3ddc7d0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691c94325a7cde8041a4cf4aa1f9c1b17225efbc206fb3ba9b38e9bc7cf95638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `199e19b61aeaba8fe2e6a4898d5cdce705e33dbd27ac0a7cc02cc3fb16cfbc79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b36b14c48f5cdaa5d71a99e4761bf5f9ee477ba75aba1cdf17a8d1a72ec3eaaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4159c961b69bcf881114da4805de268c25d9a148ff38ab9f88d65f9e317a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51943798a80c247d2f44702baaca3bf8205a0a5de2ed7557e5bab9f8ebbe6968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c44e3ad5b24ee689941225876c73ee5542d47ea650482c4e1800957afaea5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404f3a1f34568a05aa480ed1da9278724a42517612050361b50b4d55769aefab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d76a01d310f4e20b4ec8ce4562bb7e461254b119bbc2dbf007033f206c62944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96242e7b5abebead732f00c0ec88f1df64e9eedfb870dc1724560aa3711ccaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54d555b5a16ecd452ce498a80d61c2239b0912c961c0fd7a321aac855d64bcd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2567c74e6a21ba9e94e3be9903775946aeb6603233693a403da83e9081366dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30965402cd89cd6d1a03d89eca6d578b183f34684d320aefcae14142a7cf9bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce4d0a4046b127f98fa6d33b143c1e4b816aa20cd5ab0a108e0cf87d7f38d1f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07523a23cb1ac3f0bffd3e022f74edeaa93dc9e38aa7b7ae37c291ba965efa77`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method uses three distinct branches for nil reflected type, pointer kind and other reflected kinds. The control also distinguishes a nil reflected type from a nil receiver.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)

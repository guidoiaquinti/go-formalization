# Independent review of `net/url.InvalidHostError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `a92cf89ef91d478ce9dd54e78cedb08f47fcded9df61b02061398bfca010e3d9`

The method inserts a quoted payload between the fixed prefix and host-name suffix. The model preserves spelling and tests invalid UTF-8 under the pinned quote table.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Omitting the host-name suffix changed a fixed result.

Previous fingerprint `89a1cbd69efd53479fa5ad3798028f06ae0aefcde8db7ff936a79375da188b66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dddc5c075a3b4caffd93a6617fd5c4bd23e0f37bcf0dbdac220fc422c47309b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ab73f51820f842d0cb9c83174e53c2c6a610c49fd3691ffb1453be7a1531c23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25ed4d10661f7611dc21b4b8c4060c81636fa9dea9a90c5b9521830448723a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ce89e9cc20159a83630f8b500666166cb50c55067cb2b8ad89ff64e2c300685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0021a4d1d9046d3cf52cd69bd7d1c6e65ddac91688c08dffa9e0e20dd997258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a1a74aefac2c59e547dfe655b9eb69a29059f9c1c0b72aa457b84eb396e62a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c44bac46c0626131b322ccb7ad90c7b78ab1f04de82b2df2ff29c8fd19315ce8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e60011175df065fbe0b8992ae56f0b7f50c73503dfe5561698be49d4f0bdc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20cca084fc0a7de39027075c3a334b3f1d20e079cba27491fd4c50067486bdd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8cfa9f341f2a2443b73a842fed960034c60df458bc9f54b06a4349bb0242ca5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e66bd36889b33bac6da156fcab6fac38ae2560b2e87b4b143c7eae4e82653f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cfbfb2a702f898669d614037ba9f6d81283f6bdcfb82ff52c76899d157db825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dffd42ce78f72ee115153a791149db3efe0b3549f3b5f8d1b95b3860f983999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28912a04ecf854ac393e157fe967e606d5535752f27496f0c1b81e8d510ca2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3beb35b5dff45c5b8bf1963e65021a14b847e6bdec26c24b73e6dfb6965963ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce9967487e66e106ef34c58fa8b36ed704dd4ad5e2f2ca02a7a0c400218df93c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efdfe8b3d266c6e827d969aabe2c2783d77cf06202bfe2bb52ab13e43e72c3da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9587423e71a4ce7a85ab3080d56b6ee132818c359eb8cd8b8bf57ca5518fa0ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9bd5d932086a259f3ffbb19beb6ff3fa1b6b21b59d35f3c34720c2263f6e27c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d004db3cfbb73e1c0ff89dc87c8d0057e6a362287cc62f2a2cf129e8b828c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34703b86273f368f080cea76488dbaa5392aa38173c93fce4a7be24adc5a8ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c36795176fe16288c2521d979d2361f0659560cc3ba958e7d9b96cf9d3e2d870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c025dbff88aac1014822afc6f3456f5608112d1ff3b592a3ad7b8312ff873af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eef2920399339a4674871cd1e3687e65dfaa426f3b74dbd0c66cc67ec956a513`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d174b35708bb0fc4f6e3af00637dc862be2ef5f7e12c685a78022209c09065c`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go adds the exact prefix, Go-quoted raw input and the host-name suffix. The independent literal distinguishes a malformed byte escape from a literal replacement rune, and detects dropping the suffix.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

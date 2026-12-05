# Independent review of `math/rand/v2.Int32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../../difftest/math/rand/v2/global-word/check.go)

Evidence SHA-256: `7737d26c4c4a93819c3f093eab9ed09e633905492db61bbd769cece3f610b4de`

## Independent review, 2026-11-28

Go delegates to the global Rand method, keeping its high-31-bit result and one draw. Lean proves delegation, and the overlay observes the same call and panic outcomes with an injected source. A low-31-bit extraction fails 62 of 68 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,152 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `e56d45be139c36ffdfda409964c7932a44c3d1ba50345672245a57d8a9deb7bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8abdf1f87fd364e8439faf77c208fbe4f78bb1f62b10e4bee2e3e4f16f88c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2418359be257b11137861d38391f3a8317d418d92a30c35dd7fbbe2557e13ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef32317769b56b624c8035c3e0de0015dc1988d81c3c8199dfe72a7d20b7c995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `617540ec88f468ecd5f381cd6558d839066420a03515b6315199ef7d4da2aa12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61f02990eb3046dda01f7b1338b17c4df6a76e3be8a2fcfa1eb796dac106468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `887081537efa59dc2f99fb58135559aea75bbb56933096acba7f62500242d99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26df91de34b21e57efe54293eafa6d23d043744c717771692337b94a101188da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dcf476c176845a7b03f2effc177965d2bda6890f0bc2ff47ca88d106e73e6bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a10362aae48bce93dd40d7f0d8b5dbc89e7a680497f62a5b319b189e616b300c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `477ca58c5dba03dd5c81e5f33ffd52b92aa73dd8abfdab4dfc7ecb56a0dbb25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d114b3c5ed9f21a1c37bf1e2a22e46eb3521ab423a76c924452f34b24828983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0759191928903608116660db85bfbac94b3aa742b1586d2102c8f11c89c02a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487568714bff27e04a117ff49b560bfd6fd761b028ea36879f918be80e42dd60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c729119d08ca7414e11770e02819a962e404233cfeac6e3f863314b0759d5ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `051c44107a124fb4ef0301a0449082c7b2cdce6f000522e6ba7fa148d173cd29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2631e04bfa7bf7d67eb611d0d6158817d55fe68e3244305f7b6db4ebe3f32e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b00155c119219d37ec02a281f848710e9cc0717f768e7f34813827029bd4e24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95e5255119906067580e11beee1b8e7c0e9869134e8d3f634360e7318d9a2a9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deed1f93954f162e42be9f43c041c2fc26a00e77a0aa1633ff05c6acdcf79226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb97a5058d1f263daebb5d0e2289bdf727edb1470740781525b1afc592083f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aadf7c71d09a15573b3e59896b24660f7535389ccaa221838b1b216d3c1d420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b537cf3e590b03cb0b084adac778a744f62510cb6c8fd7f6281d774870f683a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfabf8a20d1cf2363a24e68a89dd7d621edf212eff9f0d8c3eb9d256a6af5bbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff87bd54f30373626027e9f9edf076fa0b2934abf93aa25fb91ab1c999d6b7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068dca97765ca7b4c3f43000a821055e6379ddba0c16dabef2b456165dc38fb2`.

Selects bits 33 through 63. Choosing the low 31-bit interval failed 62 one-hot inputs. Direct native calls with a temporary serial test source verified one draw, exact source panic identity, and a nil source failure before drawing. The overlay restores the global source after the observation. All 61,152 author cases and 68 independent native and Lean cases passed. Author seeds were 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/GlobalWord.lean) · [Comparison](../../../../difftest/math/rand/v2/global-word/check.go)

The review checks the delegated result and source effects on native 64-bit Go. Runtime generator output, concurrent mutation of the global source, and native 32-bit verification are outside scope. [Reviewer control](../../../../difftest/math/rand/v2/global-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

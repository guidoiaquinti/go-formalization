# Independent review of `index/suffixarray.expand_8_64`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ExpandLms.lean) · [Comparison](../../../../difftest/index/suffixarray/expand-lms/check.go)

Evidence SHA-256: `e0cc576e200cd6b6579cf67e5e1a937b033303754fd068d7346196f46c4f59d9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc906e6cab681e49b8e50944e43ac12b9f1b6a632ddb4e9f0679d7d31a26e570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ff4372f8434b4417fc798802a06952f2b0f063c57bd2747974e5c0845b9b13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5bf85a9de689dd6f81afc02d62c883e43b90755d7d3e114547a7029f49a7119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c5b096e3fae5d56686d62c1ef0c478b4f515c64befa64ec4a791add1898446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b3b7a1d995d9e9bb992c16ea5ec4e4993865e423f3e4c4a5ed96df865062bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43a038da75bc2790a0f094cdd6ea10886cd90c9fca81ec07f3559e6a8eb10d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1747bfbcd9dd5301ee13bbbf38b83aa0a61af9c2620352d7c2274ee20c7ee011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f615c72131ef33869034e39c0cd23cd575dfa70bd3dd7499baa5c1402b547869`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42ef2f07e76a5157ad3a6d5af020a2788c528a302fb731e02cc31eb016b66875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb186ac4bfaa04877c2ec2ec77bf0277e21f9ebe4c846824437fa8f6cebebce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29aaeef92183e1124066eedbc6266f1ec0b64e41193798ed5fcc2b120688a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2309f544d1b195809fe33855204e5c2b80b9d0325202f0f8f52a31f03cba5c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68bba1284514c15b6fafdcfec1f805737068bcc609c69618e4e000a00cd31910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b7f294d159cc6d6ae0bb66a73c01f898c16d28a7a6569fd3813b9bf7306acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2d895e6fd13932e4c1721150955c54cba45bac94f4947904ec47083524c1077`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a557fd8b5254ded6f4ac83cc4a093dc42d2aa46953851d54bfe2e245f4ab579c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1d7806299937c748a7c36efecde0edc35004bee1be92cea774eee4c09f17cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593d6091b68822db3a520c7ada5bcc7ac115bcdfe4fc73c4e45264a5fa61a642`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d0ac9d160d8c06eb119a22774c5f402cf5ec29a5b1194e6253d9ce5e09ee47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2750469f810149955a511b4e0720f62381cf76056b181f3cbb51e82a1c79c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c64a68b5dfbec7f773f9668067b79b440591ad83438f514fc232fcc8117392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f06f6dd8aab027ef0120a037646ac26b0d8e94a42e08c8633f012ee7aca5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bafe4fd2bb5cdf0ee033a93154e607bedfd378c787294e309ea23f88aeffe688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edfbe77c3a30105f25261445fa2d5d41a809b3ff7ae21b26a0dbfff15c0c684c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99dc6319e7bd6521623845505457d023a542046179feb77dd53b287d64ce9ef`.

I checked evidence commit `95f1348` against the Go 1.27.0 SA-IS expansion loops. The byte specialization uses all 256 buckets and signed 64-bit suffix cells. The control uses same-symbol LMS entries and a high raw byte. The backward sweep takes each compacted LMS entry and reserves the highest remaining slot in its symbol bucket. It preserves the relative order of entries within a bucket and clears the other suffix cells.

Pinned native Go and Lean agreed on 8,178 exhaustive ternary-profile rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/index/suffixarray/expand-lms`. Four independent rows passed with `go run ./difftest/index/suffixarray/expand-lms/review` and rejected seven wrong field expectations across the variants. The controls cover equal-symbol placement, zeroed holes, nil or cold or warm frequency state, and preservation of spare backing. The scoped kernel audit passed. Scope assumes a nonempty lawful sorted LMS prefix, disjoint buffers and representable indexes. The ranker in the oracle is fixture generation. Sorting a whole suffix array and malformed intermediate states are outside scope. [Independent control](../../../../difftest/index/suffixarray/expand-lms/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For bytes, the model reserves each slot by decrementing its upper bucket boundary and walks backward to preserve the compacted order. It clears other slots and retains spare bucket and frequency cells. Four fixed rows checked all profiles, rejecting seven incorrect field values across the group. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 8,178 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e6848148b292bd44ee080f63a1b676eae09778cb641499d1ea58ecc515963820`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

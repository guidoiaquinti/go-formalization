# Independent review of `index/suffixarray.ints.len`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `e01a6eaf18ed5d7fbc63ca7163b53358145dd9a4fa687a031ed4727e0243e286`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `133cc6bc79421d46df86d7b766e6fcac9c00f49a251b4059f4ab5c1765a36418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5015fb87ed0e5125048efe62b4cf9f3b13bbd4237d120290a84f28f8d35f7284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6470ed04bef4739ed3003d1d5bfb970d7ab625465fbd95decf8cf1f93bbc71f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a367587e13b0de88c8e38d26fa45f5f989ec27b572ceace73cc6b5b6cc2971a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec375cd3361554d7491023d4b4012975aaca6b01f5e8162070b23c002e05c00e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02385087ce874fffe8eddec518ab2f4210a8f5f0fb577d502642a35415947dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2734fd7bf6d9e0fecd6f8f2f7a94cc4d1b646e54c919c668a326471a715f19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90d3dc3614cd52684bc40d1bf5ae70e82d34fb43846c87cba0fcc393f64084c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399b8bfa3bb834005df2ce165275df0706fc35d116b65cc4489f36b731fb3775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e3e7b16a1c0440c02420b79e16659e462f05ef513944737d0712bd7b188f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c810bf7044dd1805fe0d4597d9621c801eecaabbb3e1d44d50f6edf5b3c5a03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e0517a981cda6dedeedf8fa4d5c31034d8b9412f5c3c7fa66925409a24c0f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aba885eac9bda1191b1bd54f16ffc5c55b82c59040e5ce1c6f20c54c673019f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0bf31fdfe04bce041ac57cf9d489375843efc061b2a19aa5107852fdaefa279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ca898bf0948e23660fabe4bb7a351af82fb824970efaa48698d6f24870804e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `748c02cf4af4bcedbf879488ef55a076bc4c59ccea435cb86ce93eb22e816e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66bbbfa0c27462c9a489d2cab6d4f6e1a542940ffad8ce92e4cd82815ce13b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a44cab1a7eaaef65af9e7dd603c927f6bb97f34ba80958e712776be5e10854d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fda7cd3a1387647db514eb0bb08c2a93030d495fc8e2d33cb0722bc1d95bb5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe04b401761928da923ba06330efcc716de53467f34096702bbb4612b800148`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd61d8abd7da6847a93409d17869e7de4c816a2e1765b35d2f37a61b15d90ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8695d39f8e8307ba29ccbb978f850b3389251240a24fa901f07fa4b91cd6f60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a809d8cafccf21c0a99de8131e1e8bc84cd01cff745f6c12d4246721e8e9f5fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `260361aacceb5d1b90ba4c248de95b5cc473d5880f4981b0a98d294487af7702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0535b3d42998f64dd548b2fb9ca7dac7b64210e5dc292247e9c5714dc7734baa`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The method adds both visible lengths, even for synthetic input with both storage widths populated. The fixture with visible lengths one and two detects selecting a single width or using capacity.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method adds both active slice lengths even when both limbs are populated. The six-fixture direct native control distinguished using one limb only. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d07293c08fa846d6dceb17c85a8caf689473fcafeef55233830abf9e1b060bf9`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

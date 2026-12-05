# Independent review of `path/filepath.Rel`

**Verdict: FAITHFUL**

## Current revalidation

The model preserves original operands in errors and uses platform word equality after cleaning. The native replay exercised finite Unix cases and the Windows observations remained modeled. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `3ee9a7b5d6f25e9ec1a3b9472d6c7c9b5c65abd3bce17e444dd4049c981185bc`

Previous evidence digest `9d7daa80e03ac89f02a268df28b27b7028d15b45d65090ca234afbb41b66476e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `603841e9ae458c02bfb1081b447562708f79d123453f944dcbc540f622806949`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0cfa5c18f5ca8281cd9037976d14ea6b15eafe289ac43713ccb32dd36e0b3a55`.

## Independent review, 2026-11-28

The pinned source takes volume names from the original paths, cleans both paths, and compares the cleaned results before dropping volumes. Lean preserves that order, the profile-specific case rule, the root and volume checks, and the construction of leading parent elements. Both retain the original paths in the error text. The finite result tests exercise equal paths, drive roots, divergent components and invalid relative parents. The Lean result also distinguishes the modeled stationary cursor from a finite return. Native Windows behavior was not exercised on this host.

Go 1.27.0 and Lean agreed on 529 native boundaries and 60,000 samples with seeds 17, 2718 and 65537, plus the fixed Windows model observations. The control passed 12 native and 26 model fixtures. Using cleaned paths in the error failed two native fixtures, folding Unix words failed two and omitting matching rootedness failed one.

The preceding evidence digest was `bcf4b5a087c3ab86078c573b7a9762e8edccb88544d28eaded8a11d9d52a5ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae54412e3a31c4d0c70b9a1e4d834729c1c9cae8c02e7792b38b6b4539f9efae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb2d8c561b26f673ebebc799ce448335e28258e0b88c6f42e2679d06c4c774b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79eb23a00bc05e8a4b8ea329cc5e4213ad9caa13d8765900d1dfad77aa5c0163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1be9914dee7e5099069a6fa309b912f92fd2644cb9619bbbb8db769739a92a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f3d1b63e92bfb26ac8a1af27c3c2e6ba08e1279541ad92ab5c7cba93198cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec53cf1af34cd79db8ad8de0206ce0b74edd75b3f285b2316784170df32ce334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468dd67b9e0896b7380449213e32c9d330f10a66d268b3d912910634389d476c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53ecf3cf03364c0ec2bda15e6953c346de0564d6bdd95760788273231c0e0be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5251ec4fb75288ec9e0bae3fdbc24c3e3237ed82e8a4f3c24567633d0cfffa72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70ab3f90cf77fb2120d0282d64957f096acc70b2956897b1be4fe2a286b92802`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276889387baa034f5ad43825fba021c7d4db4eefc02df589e5e8dbfc38c7ffbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b63704ddc7edfa3b60a5a8ffaf87c4a4fc886fb84d8019723694835bab53a2ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `796639f38b613679a4849e89e2abbfd1acdb4be16cac98ed31449e7530b750e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8beddc782e633a7de5f74c563ae6b3b2c2d2af27e2ed14e52599d268a12b18a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19137bfa617c3a14fdcad0dd68536502f07db535f05bc140c75c1ed55d35f5f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4bc6a917ed8b5c20f67bef8376d7a79065e9e4b340106456a8f7d4d3e5f6502`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847dd563010ad86e54db6fd8abf2b129ffb8a1d320cd897acc5f0b7a4c87f77d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf4b05afbb396829b52d6d7a0f8d5f856698fef2e743820e7e9480d214bf8ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed9b41beb49749e2b0792b42aadae88985cb74891cc5b381e5e5b04a17330b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c996ad28f5a920a1f4bbf9ec753fc13dcff891904f96f89512335adfe7b7f275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4bfca29ebaf7c578dcfe3653d3dd869f847090d1eca2ee925bfe4685598da0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2adfecd4b7d548167a25a11cc0d1a465e9faf90f50bac45a57cc9f08ef460653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d50f7a374d3d87aa0b8ab3729dfc894fd5d82f2e90e818e45ff0e99bb2d6dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `402d359cd5c8531f6500bd208f226dec78c83cd09f9968bb7b9771be8a679d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ec63d83c73ff92b880fbce10aeea8b10b27fe7371e522817d8ade91011552ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97deb950b3cf251640462febd80d0746b99b43b9cdfd91d38171b39a8b986162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf9c6035a8d1229c9315bf9b960ea370e01ee7ffe57a36a4e06f79416d06a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb169e1ddb6bd2d5a839fe3c4ffcdd4558b423f076db39d0b27ef51c105eba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b75688eea2fd176b069d459dadde353966c4a3307a0f3602e7e161f80aae30fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bcb04f0591ed906da1bf8583616abed21d5f159b0a2133916b2cde4ded6ed79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299511fa9678567b690ea31cbfd5b21a53a6ad0d8df125dbd8f12529fe7a90d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7c1a85e9c86ebf9d3626bcefdaeb870166bcc63b33f075e01272b4e1dc9ffb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `917c4cae911ad63a65bc6f36d6618b0443e903c1ac2acd8c866f0322d6d032a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dbecf1bc7cfe93b6aecd3e70e1fd48db07d32d52db3b5a75710c794e58615c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4240035f7fc73b16545ee2d227e87cf3ffa40a237c0809ed3e89b07270cc865c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef2e5078a4c23cc22b2fb16738323b316539ff1d5010200bbd40e319fc520ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9246e36ee09a010ec0e62898a03b849789dd856150d67639707585e52ace3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1140ed290b79425484a61fddf98c8583e77bf77cd457c747431320faa1c91e81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7397a67a010248e7dd89f2626c5b3f044e4e7d833d58331d0f4243fdd05afd78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6773ccfab2325663c9d609098a326ee3b66189c23554f9f0f31eb4494efc12ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94beeb118e7eeaa490f5eb934aae9ac7b3b7e4abff986c14d7f66566bbddc79c`.

The model matches the pinned lexical source. It computes original volume names and cleans both paths before comparing platform words, strips volumes by byte count, treats a bare UNC base as rooted, and rejects root-parity and volume mismatches. It skips common components, rejects an unmatched base `..` component, and cleans the synthesized relative path. Errors preserve original operand bytes, including malformed UTF-8 and NUL. [Model](../../../../lean/GoLean/Path/Filepath/Rel.lean) · [Comparison](../../../../difftest/path/filepath/rel/check.go)

For a bare UNC base and the same UNC target with one trailing separator, the whole cleaned paths differ, then operand preparation produces two separator-only bodies. The component cursors consume their separators and become stationary at the end. The original extracted Windows code did not return within a bounded subprocess observation. The independent cursor trace shows the exact non-advancing state and Lean emits `diverges`. The reverse direction returns the original root-parity error, and identical paths return a dot before component scanning. [Finding](../../../../FINDINGS.md) · [Reviewer control](../../../../difftest/path/filepath/rel/review/main.go)

Pinned darwin/arm64 matched 529 boundaries and 60,000 seeded cases using 17, 2718 and 65537. The portable extracted pinned Windows scan matched 60,004 inputs, including 10 stationary states. The independent control passed 12 native Go fixtures and 26 fixed Lean results plus the separate divergence observation. Cleaned error operands, Unix case folding and omitted root parity disagreed on two, two and one fixtures respectively. The native Windows subprocess control cross-compiled, and native Windows execution remains open.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `path/filepath.Glob`

**Verdict: FAITHFUL**

## Current revalidation

The source enters matching at depth zero, preserves literal path bytes after a successful lookup and returns ordered matches from the modeled tree. The literal branch has a theorem and the recursive cases are exercised by the differential and control. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `211319ac201934290efbe40df60c3c5e4d4799c81d68cf273eb7afa52e5c0f1a`

Previous evidence digest `9109c457258b3f0062eceaffd9c8aa792c5257af8fcc63f59d3a1f713b9b4853`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ef38ac1c60084184d73c4533644d181f377848939a4f7e174e0195ed4d00be73`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `92b465224a8e086656977d01840f463faf9f903a3eb77a620a8cad386044bdee`.

## Independent review, 2026-11-28

Go enters its recursive matcher at depth zero, preserving literal pattern bytes when the path exists. In the field with metacharacters it searches matching directories and accumulates their results in source order. Lean preserves the literal, recurse and nil-result branches with supplied filesystem observations. The comparison covers 276 native boundaries and 60,000 seeded observations. The 17 controls reject cleaning literal results, searching only one level, and substituting an allocated empty result, with two, two and eight failures on this host.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `bb153707a0f14a604387520eee42c06b17f8fecacd3a1261f5b179ef2b4e6adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d493ac0f1265283fb08b5b35801b6ccd79c91e97ef5db268cac1baa5f40f79bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b580ed0a49f4a451f109afaae8c6d4cfb06a1c0d915a8268de5afae39b3c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a20b9f6b9e479a27f67c114f180811169beff1776f064cce7b3ee98f038a0dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `156b3c9aa703f4d7385d93cf333b7e5728c9864db383ba836134c9d9d6575b95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd48c1e16c41a97e82dc602f1c4b748f214d84fbb697cdef24ed6eab683150a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd86b58c58ba5df7de6b3363a507f8f8f3cb697d11f8c3cd323468a61a81fc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cff3c12da968f3664e189a1b9656a02d0e237ecdb7f6f7c7dc10a295ef63722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3edce31da7e8c283f7f5913415257367ef84d6a9cbe08a3fc3b158340e49b6c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5de9dd845c109b5fa62b1309a47afcfa18d0024d8745f2ff2a4e92b2e226a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c70483cc40543d9e9caf4654425674ad969227519dd0e5c7289415e1c45d474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c85873ce6c338d0aa63dc65ef3a67ce853117824f05b1e571738aa5ca5dfec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e1bcd47d24f08da5b7a4df51d90611b8645c51107397c777dfc990129ce83c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed140d9253a3a7c18a595e692c448ccf78b8ceeb441678c7a2b671cf03124568`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04551b8511599327fc5117a6daa8f8e677b724e11fa7dcfd77f0f6e4cbfa001f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4547824a64a65353ab0805504fe2726835ab30b2e2198334c5871820bb4bba47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f90c3aacf9dcaa2ba0d0ecfcad75d740b2985a74abd88d41da4e2b7ea13f528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c0be6b2fb219d67d8a3f66887c1da189ef7175fa8e20bf16e115c2b470bc7ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0192fac4fa716d971aece579893b2a78a15d37af05c5393a1e8b70a6d91782bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11365dfdad68959b3f24cd4ceba5d23db2289f0d7732557d8e3aeea59e22d635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2d46def4e6556ecf4331a2d7aa47b8212baacad943b05493cbfac7e08087249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d02685f9a0190582e38b0aac1980699d973d7560f86a5f2a920fb051f57759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `956acce9cc80541bd97fff72c7c93c9e02434260d5f7d8bbfeb956376591354d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0566b0bd2678b1b91ac62499474ec0d95a5364c6c340f5e561249f418560e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `069ed444dc6df9d7746a1022e88e29fd2b469a815135f040d875b9d0d8a4d6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4c8dc94ceb71154d9b7fa9d9165b42fe8a4f243edd3b7ae3037b6e3b9100b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0719d897db4b9c756fbdf7d864218689db9980ba6299d0e9278ecd85420c924c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64b5a1db841f8a40fd2459ab9965e89bcd351e1773af9d907f3316d1dea27f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9144b556df4f12df6a9d8744fbe4d66fe75998b7017111662cd657e632733dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cc14b63da77e04574f0632e11129431aa61d78a3a39e067be9d5c681405f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744a5007d089ed982c6a12cae9c62445da698c3f05e04f774fc6a684dc5cc255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8751d9fe4a6edf0de4120f14c2109cd087e1fe49cb4eaba3ea6b6d6147292593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa00301316d7edc856d64766d8694737a93051e8d2e436a75418f1f73909534`.

I traced the pinned Go 1.27.0 public call through its private depth-zero invocation. The driver supplies depth zero to the source-shaped Lean recursion. The literal theorem applies when the pattern is valid, contains no metacharacters, and Lstat succeeds. The fixed fixture adapter preserves native lookup order for intermediate directories even when a subsequent parent component would erase them lexically. The model takes filesystem observations as inputs.

The author comparison passed 276 boundary observations and 60,000 seeded observations on darwin/arm64 using seeds 17, 2718 and 65537. The separate control passed 17 literal expected outcomes through the public Go function and Lean executable. It covers two wildcard directory levels, sorted accumulation, literal raw path spelling, nil on failed lookups, nonexistent and nondirectory intermediate components, a traversable parent path, and exact ErrBadPattern. Returning cleaned literal input, dropping matches requiring two wildcard directory levels, or returning a nonnil empty slice would fail two, two, and eight controls, respectively. I also replayed the previous directory adapter that lacked intermediate traversal validation. It failed both wildcard lookup controls with nonexistent or nondirectory intermediate components while preserving the reachable case.

The evidence is scoped to supplied filesystem outcomes and a fixed native tree. Native Windows and Plan 9 execution remain unverified.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

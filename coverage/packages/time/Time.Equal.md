# Independent review of `time.Time.Equal`

**Verdict: FAITHFUL**

Two marked values can be equal with different wall coordinates if their signed monotonic readings match. A mixed pair instead compares wall coordinates. The theorem checks the two-marked branch and fixed controls also vary receiver locations.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `903f3e318facaf0731729263259fd4eda10e59cdf021cd319529de9149efced3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f677618c0e06575dff87241bb9e9901f216f8fd197b57372518035ab47c6c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4b4cc1e2fd6484674775bfeb8e8250fd65d39500c5cf0cbbce455e83faea2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b72ccc11884a0f974d2158d0c5deb282ab6e53b8fec743e0c2ec35174a114c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e57f6a007eab9988eb8b9ce614cea06c974db712778624584b8d2bc3fdc4fe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7ee28bca50020168cf0afbbd1956bb78bb4b964714e5e753bcdf41d80253df5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee91416401a30ad7113cfb2c9cdb78c5d7c97baf2b6af54ff8619b8a7af5971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dafe49b27685d6a39f0fbb0245a34b4b99180be4dd41f56431de01272a596508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `228eca1726a16817fa05649bb47dd429a970b85e58854eaf29e4a229cd28de21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe4f2af3b744a687b982395e16a482b8cec7c229594b8ed85503313712c7a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9abbacab1d3a3f1b1056fd74f620169cdfa4d63748cc41fce92f091c4a360102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ccefa9048c030e4387ce25be8d5102fdbd1ca24c68175d9b343b923d060aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8894eaf4e750f0bbc2f136094a5998fd2770d384ac29d2b3e3d44ed5f72062c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04a8199b471624a935b23ed0c4d958e98b2c9fc75b3dabf1db8f921dfea945f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2258bbbefe4c9b41dd505dbe9403b69aebce689f66d687685c13b45b418bf3cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c62db6c7102eb50ede53df948596111ba1ae76b19e7fa623f1b6ef2024503611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4411aac8492d0e970690d107a989a168cb56ee3d17d01f4ff313f502942a6686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e53f3df5e2f04ea4cdbe9bdd5f227b35c67406e05c4f77f327b83a060dc520d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a48db08c4a870de240d774d052fa90ca3d44681f93513091e91b87496f0832f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc32b4f8abdee222f8f27117450afcdb37daeb08fad6563217dac29167984aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75cdd7e4b07de41c269363591f77cf7aa09c93b6d8dc42125794fdd3e4440353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ba04748b30da51ce52a7ee6017282d302f79cd03ff5b22be9b248b5f485a57c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `026ed8c126762ad2062c6171dd1fb85a020c86db73f0164f409d447e0c78461e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072bab56ca4e6759bc4b09f3ecc8d5576935afc58bbf4bd9c039c1ef51c4aad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65bbf785be33c3b47dca4fdda97096c237e5b3bd681de473b168eb9a3f214121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68638ed3639e372fab2549809c99853b2dbe2fec2f8615fb507360b22735927b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model ignores location and selects only one pair of monotonic or wall coordinates. The fixtures distinguish marked equality from raw word equality and cover fallback when only one marker is present. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8899a9aa14c0cfc2dca3b9a3a6a2ff982d279ffd7ed712692a5838c8110ef912`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

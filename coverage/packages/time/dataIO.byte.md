# Independent review of `time.dataIO.byte`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `5c36c7839c4f05cfef06cfca737dddb0fbea0b6187c608c4242bc043f86950d0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81faf6bb719e347368dac17ef4c3f97d796f06d77a0743ab5286b126d822b9a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5821882c89806eca515f53ce2fbbeb89e75806d8da1d359bf7d9b3c7a7d5b69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d32e1d16acd5f44e8713baa0cdf504b26c92534ae51c809ef7bc6bfad8e42cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `812dee77f6a9130b5951c95f2e863e86317f38b47944f2089af2ac0f6a3c8c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feeccf355c93efa05d9ac9dbd3cc40b7e7d52000faafe641d3544e229a597a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f240b01a7a96eda341afc38cd25b0c0f724d7253dcbd4fb4e2b27b8b3792ab6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb059fb53acba96961d52c3f9e02b0a17ab63567bb803b4df8687b25215f7867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbaf324ca643b85d6369bf11cef98273ea3b074b80a969fdd55767ea2dd0f76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7966f2f587f449a387f440d3d842e666956b72fa75735dd52b5acdaf3d2acee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408a5f04aa3a177cdee77ac74d527079538f0c1c3ddb61fc7002280a4ca342df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a9d0a0643347ec07af6714061c2b69759f6118acea253b50b28ef1774709e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7707ef2f42ff2d15f44d29a7c00e2206df2d178e16e85b27c2ae792d14181dae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f837c251850442bbdcfc84c80327b9144810fad884143163bb1b4a150b92b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08c5e09f3b41a120822a8c889cbc48e598b19abde1b163eee2cddedf34daca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33cf3de634068c762972da870c1886cd1f2b48f48684f090f60bdcca223f9956`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd253da2b934c8fdafe8cc9cbef4764389612bf9f1b3cfedd11a0f30a69f251d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a3605c7204a59632673d46b5039d9c85e4420eb173525da91243f172f301f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1322e2bba3bbf8f15c174f1fb4d3d9aab86d0a53950d51701c5f8b0056f1d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6980db317478ac50c6d6b246067b50e9fcee839ed1c5f0bdfc9c32f18b1182a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b11e04d8577afdf8eb930f08ceb1a248b39090406cd8dcea347128f2a517c88c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad15bbc2a0eab299948ad076078205b2251c3002c4aee78f73e52d7fa2dbc77`.

Reads one byte and retains the sticky error flag. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `91c09c4130f48c3c0af1b7048f8421c429a0eba73e11931d9467286f25f21edb`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper consumes one byte or reports truncation and keeps a previously sticky error. Unconditional failure disagreed with two independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `67cdd20e9ac53b3692b95a1c5b6b3337332780663a2322ca8b22ebd9399b174d`.

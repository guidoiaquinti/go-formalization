# Independent review of `time.dataIO.read`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `a65fd0d400fed4788e3beb8fd390acd3be5b5245508d270397b39ce965e1837d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47fa8d3d445f3c83d6ba4c5e498df91339cc8eb970d7ec1ab068c5629ca85f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63637c45b6b91b0a24dfebc167617558e7ef322736814b9ade3a743c782788f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b744d276a9265f93cf09effc18e3edfb5233d4dfe6c05b921d67fc07541d6fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b391534f5dbefdf9395b81801367f2b48b4b7a00d6222e006fc42202e28059c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `966a76cf8268a94747f42faa0d97658d21469ffbdef2d25c549e40efc93a0886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `544d3f0382e7e57b666794fb9a6dbd87e92b21331ce69b62afe9499a952eccb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcd2cd7a265176fd00c9bc73959d21739d298796d7b7e4f427b002f1f193925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ad085dbac60abcc110df8401704bfe71259a4cb9fdd84e862d4fbf5a32cd2f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b38de0f44a339f3eda8ea157caf783daa2cccfbbb500f3f21ed798735c1812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `492711580a376cac92551945fb7e098a9c9785080ea44bb88ac8144cdd3b9045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff0720b9b52046e68f99035cbc0dfb3b493f567212f589ec05b64f58ac44518`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab00d2d798ef671f391b4fd522c71e970661e50d4356dad5515c79baeb41011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca246ba4300fa72f2b63ef3c3c88beab3e51c110b9567e779ee25b6047afe6af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2eda7893f42beafc2a0b2fd06d95538d0497c981a2093fde7326aebac3f80af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813d6a269d2f4ec52b9543cb8677b0e877d9a7c830a56b4e0a25da8be0928f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f05c0e97133022395ec3bdf301b90ed618db3b0c5028e243bcee9c2c13b57f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a09908c380e576eafb60e96061f65cc1780b6b1a4c2e319fddc8b5609eaa989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1020241ef46b9d3f5a4cec12a592097bcfc023bc684a226774ed45a874e840a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6398910fa9aee5966fb82b0af477f7fd886e1493098058f72da8399357e1f814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675d7a91232d9847da95db74449f7c4037c0f3977b198843452e264d7d030c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fcc268a3e7c92590482872aff1f43ce58469cc31ccd7b56572bb440002727cf`.

Reads a byte view and advances the cursor, or clears the cursor with a sticky error when input is short. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `a96d9dc8e338ed5d085ac9f007e22b762b58ea932c9023b193bdc94909be30a2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. A short read clears the view and sets the sticky error. A successful read returns the backing prefix and advances, and a negative length panics. Independent fixtures distinguish nil, empty and partial inputs. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `92bbea3da0a6487be86bbe9de481704d956ccc1c933b548f4fd5cd171c41efd8`.

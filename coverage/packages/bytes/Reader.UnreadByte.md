# Independent review of `bytes.Reader.UnreadByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderByte.lean) · [Comparison](../../../difftest/bytes/reader-byte/check.go)

Evidence SHA-256: `31c5ceb1dde8b7345f880146cd0053f09937e870e37989bf34ee7000c95f9225`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `45b31a81fbfb8babce0d4c17640f90a49d36d11d64e0e8d397acbd3e85d64683`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5eb526d37bbe5c780df6781e091ab41898f9ff17466aee5537599b110cc8ae3d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a9ccd901efd7fd1370f9210083221420a2c1b6f30ae1126df8da6ad480acbc1d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `99dddd1a6570958abd9e5741573a406b175c297c0b326acdad6b15fc54c70a2b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6b771124c9298fd58e01371a482ef6f247f10c976340cd6c0b2ae218fbb20eef`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8f308ae1685bab98d9f6fc3b72f42f9c2827eb9b61fd804aaf1f11aba621d04`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4af828cdc61aebb65037335950795da942dfd409989b50a03f0f3752481567be`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `43269958080cf123d54bbac18e6497ba9210e109c52bb4fe6afbddd4d8996b4e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9258997bc0c08d63fed141a221892793c3b5ecc3457e95bcd2950ca4f0bfd986`.

I independently replayed 3,859 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `472149f60f27bc435c4fcd57ad4e9d27f3c2463d4e08cb5d46b8f02225308dde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613e50a702f7d5312630a462a778c59d6035c45ace3ad4b3a651851728ad5175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b81b28d13cf12fee71529fd882e9032c665da479edd3ddce70091891326a8b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bf0afed3adf833f1380b90b0756b3c429b3c198b119ed902c79749e737de5d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76485b543f569473902180f6f2f9a8001d798b5cfa474c4c9c819435048c7954`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b443c49d608e5e9208eae0dacb2c96977ef5bc86eb15672e77a85abf048ea3a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb2c60e393a43ba6ff14f78f7f50e206c3aea101aa1d4e0c02ccda417cff6d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93f29f01b26ce906a679470c0429f29cc8193c3fc83755747fd2d3792d3c34cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cece32c6e1a045b8ab493eff780f0ae183fc852a6bc145e7d11d70c998559c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afbf16331a7565176572af10a944dff979878e87851d16a38744ef8b04685b89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4750b96d8fcb424ab130bc8854b749459bfbca85f263b3a2445c08bac03e5ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a6b54c74e7337229fc283fe81ac2c21fee6c5339b225f8c46954a030bc06496`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `354dd85260859b1b2379894907dd4c12fc7f3591126031a9910177d90ccc97bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b97b9a7b7a352ce6a36d2b7f2b5bcccfca28de55da19cd6ff345354f97e8b88f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bb73042861ff88eb288bae035cd3737ee3e7dbfe237869b0605e979cf76858b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1afe3bcae55aae2b215034693492088746e1c7ce8a162bc641ff6016b3045aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba02223bc3dfea335a3260b57ae7db424ca938eb89036358ea6597a9689b2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9b25d5ab404bdea89466a53b865db26f56f4a4cc24faec5c14852f83bca8548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef36db39518ed99a54a99f1874d06cbb16ce272ca49aa92db9420e00ccf5abd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce71cc7caf2ad4213e74365bfad3f6163e0396bcd220b38689f6a16486d84f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `849d62910493f2eb866fad24a41be66e73e241700c9562a99a29b0ec938cb690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db6437a8bd94e409432444b62696ed7dd4b18031477dd0a1d019a89faf5f2b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd3f4edc277072be79c3b3a701605a3b1bd8e29a1ffa421ad61d96420f5166f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a3e0a489c6c01dcd897e97096ab5f4eea33b9f1a5a467520a747a441ebf73de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f690509d0b5e19ddbd84cd38294a22b9c7870df798f2965ae4bd89cd8413c640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f14838ac98841a8dd14d41ca49c46df0df9d944bdb535302d53701e2aa3c1f`.

Go 1.27.0 decrements any positive cursor by one and clears the previous-rune marker. Positions past end are not clamped and no successful prior read is required. At zero the function returns a fresh error and leaves state intact. A nil receiver panics. The direct overlay matched all 63,859 fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Bytes/ReaderByte.lean) · [Comparison](../../../difftest/bytes/reader-byte/check.go)

Nine independent paired Go and Lean fixtures passed. Clearing the marker on a failed unread and refusing a cursor past end each failed three fixtures. The public control demonstrated two successive unreads after a two-byte rune and checked that two at-start failures had equal messages and distinct identities. Synthetic negative cursors are outside scope. [Reviewer control](../../../difftest/bytes/reader-byte/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

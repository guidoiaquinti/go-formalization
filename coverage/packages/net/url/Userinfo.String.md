# Independent review of `net/url.Userinfo.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `0d2b60968901802a3a0e98ce012490444a134a597c4eed9bfecaa5b397c3b440`

The method escapes each raw component in user-password mode and appends colon and password only when the flag is set. It returns empty for nil. I checked the exact raw-byte and delimiter behavior.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Omitting the colon for a present empty password changed a fixed observation.

Previous fingerprint `5063236c6268ab4a5281b48b51974b6044a48bedb25b3a9165062f27214d2670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134bbda4c57073db27a2cdcf978d925d95b1ac1834df090c6d6a70c1e12bbf66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfa20895cdc27f7c2de4752a7a73c1a87766979eee20f36fa964e375557194cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2679af67920d2ee99ceb7c11d7ade1004fe4e2eed7800b9dbce85c5a0e0781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17611ef5deb77d9189e9b855bb51db8a2e652fe3f0e229a94d388a715ad86ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae50744406fd09c8db434ebf2f80ff5dc40ec02c1b0f561ce73a3040faa60657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad27a7a3a6740556887b529516f9aefe7a975487189dcd6b16230c6d19935d79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2649087d7d03d1756d9c0a416f0a6fd346fb813675b4aaef94a8d72ef463e2a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416e079925f040a4a7089af6cdf9082385cd77123ec80c1807632f7c32136cfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9559189f669047a7794ece722ae87849523636e1cd54de2e0bfea39f480874d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `082dcd209179b78e516013a197b799d5712ae2c0b5e579f82f21fe54bfd42665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa7d94792ba7f579f9152ce7ab1746cfbf94126ff1e5493a67c106abdbffcacc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `566327267fc10d6564cfe0b9d3ad977474f339445d473fa62099dfbfe338eb06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dce3e8383951d6f068e1a8acc825272e1e71825d028bb76e5a2fd79e456fdc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a7ddc81fe1b9e51dcf7ba6b79a8adc031d0432700afe3d87042729b0e136bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f04a8d333bae195d8ecf99443dfad01cb7c5b9d86835f3e656b57c7fe4fcf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11acabfabc8e7b6c29393dcdf6018412d30b002b0b8233ba8e68f1c269884805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f9f1a5dc96eaed55f5ea07866a7a9fcae94ddaf92594d438c6a4945342d6180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `916c2adbfeb2b02db97c4d98c5e6d07d9aa7451f12c5fffa1f1b1619813b7030`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b19010407f0643c49c03ca1e6cf075a5f9bf3cc1c3dbfaa2943f0037213063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3714be7703b04179fda0fa0c4540c1d2346d9aa31293e41284d199ddddc1ee2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967194ff1ef187fd3bdfa972eb320bdeaffb18c84722bb2c895ef4ddb2915a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3f4ec69d85aafbefe624366e9f5790660fdc6d8ab071836700cbc59874d7813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bbe43e573338472207563c1675f6c9454aad123cda3d615a4c9e543de757c6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fada9ad75bf16c06a482eedc2af6dab8cb0b950d0fcff7ccf9b5e170e277b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bda4e73762e5482d519fdb84136b49751cd5d853a52516a1e5ebb0efe8f5166a`.

Adds the colon only when the flag is set, including when the password is empty. The byte controls distinguish escaping reserved bytes and invalid UTF-8, preserving literal plus, and representing space as %20. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

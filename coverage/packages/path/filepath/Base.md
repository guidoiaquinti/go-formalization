# Independent review of `path/filepath.Base`

**Verdict: FAITHFUL**

## Current revalidation

The source strips trailing separators before dropping the volume and isolating the last component. The review covers empty, root, drive and UNC profile cases. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `52cfc94d66e68c92cde5b681b9c487c9958eb575d02c9a36b188d0e7d09195d5`

Previous evidence digest `4cc9b1e046ad446f003824b96d3f06dc728b6d9506e48d8b859c417b53357ea5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b5c22db646962d2ee1c4a9861188a8422dc47361ebdd8c1f933959afdeb1958d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9bc89c7e02013245da7c37ab8077ac1710439a9fa67dc7dd3c71571481678e81`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `1450592e61965767b32ebefe8deff7aa12934644061bf3bfbff9d7cefe8e5358`.

## Independent review, 2026-11-28

The native wrapper delegates to filepathlite, whose order is trailing-separator removal, volume removal, then final-component selection. Lean follows those transitions, with separate empty and exhausted results and fixed root and drive proofs. The comparison checked 528 boundaries, 60,000 seeded paths and 16 modeled Windows cases. In the controls, treating backslash everywhere, cleaning, and restricting drives to letters failed four, four, and two fixtures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `b462d99e385ff9441fdc3b7b6a001989bc65ab5bec81d3e6a2e871752e7cd550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8ef2f229ca44fdc1313f5750b48214641eebd991f881799844b5e2389c7d28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d8315f38cb90406bfe6ce37f9c21ee8b8908db403e0d1f1c8a43356189fc83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e29695492f706616e1463003dfc5a3704fb196acd66cf55b2885057c1d89f7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a225b046cf1f030c8b31ce28bd53c0ded1d5e8cda59a9ebcc43ca913ef016f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fecfd5488a6c308f9c6cf89486e3c74672979b37994c37ff9dcd403e11461a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18ce63c56a32d4a1288a36b76db51a09a7ded82638c41ee83be2b7064565f212`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b78fa25eb39e82ae3e11fa90b53883bb81e3bf4abc2635c63fbb327ca547cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c41b495fd0b4b7be65e2ad6a21fdb90bd15f744db1bf8ec092c6b06f2f5a8bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da962b2a69aee592308c369503edcce66de36bf8e781d15b2dee5213cc103bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74043d4de50ee2a94915e4253877f107453d68c9aef2a563535528d2241869f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2676c5977b78afb307e437c400903089597d00df656201017de5201fc8f140c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78a8a3a392b36f946ab217db83012bac2910cdb5d56a19bebd57429184904d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ba8c7e9910bb3eea6827febf0258d3eebbebea9e2279deec0c588665299e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c02921d6facc97b7788cdfe186716b2a636db5658aefd2b6ff4a6ef74821136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2dace7d6f7c29f59e55b958113a9b07350f42d8f8649dbc8fae4ba73a99a720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce7e56e294c7960cb8cb07fa2455407d304598e9b53e73944c0f271597df66da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c02998044069cd25f5ceb377dfb8cd58b04db54c61f8da87f97cf093b8ecc60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af144f9d679b5e63369f5d1509af961223d07ec71266b87317e17b33251b3c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8359d049bf5ccc6d9ad800f2a76e89da3aa0b860cc425d78c63ae949650f1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0b81f52c46d0b44a73e4538737d3fe127f599a137f22f6aacbe9719c8d18bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4682e68595fba6ffc58c05d6355a9edeb2f6523189da89949c902a35e991e10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a508daf1f6bc9b53a22626666a48e2d9ce05958e5c13059297f611c7c9f9b633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed9a6ce593a17c4872567fd0e061c35a230836123180c9b32202ad702e795db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f2989eaa8f28ac080b152ea4caeae9c9c43f18a04d56d87340873bad1336f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `576806126f27d276a447c8cb6b7e35613fadb5274481b43e7434b826dad5970e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999d224d549a98ec9dd6bcf3b79f0a18060bef5a00516f4bc15b3107b8f534c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0baa14c3e88dd6544d559a1f5d639506fa39c0fc91ac0b117efdf530ac43fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30609da3443f0cbdf615e0e0ea81bbc0a2088486f15dc1ec6d7f8e8e313c139d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18df92bd9f5cba3e7315c345ab5c144d950ae12eb1d4a2f01ba563c540ba2e0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0548a16f24ec9fa39e6fe8943024131c6de6c2e3589bd67de1e8d21a6444c9d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4353d05beca1fb170d3f499c97dc0116e7514ab48c8664b2869b1005222f964a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d842366801fc7a1335d885c110245a49f01ac2bd6d03ea1ad7aca65c8342fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d717f73a1193f048cccb75f61d921f16ecc175ef52ea1297ec3518bb1156eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41085b7a85302207fe344c9a8b07aa9e0d5a6aeda9c8f0504d9f3288cecedf23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69dabefc776e0b9f6846861c51a1d8c05d568ca5e577c9369c0ad8b9c2fa399c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d511afea84f96e90e60b3e460a2c8eea67fe3d80a8c55ce560c81147647129fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3218afca8837d312eb4c2482d15dad21332aa7a329c660f421d8207b8f022206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a21c62791e1a1eb5931212fe86aeb62b97cfc13983a22a127599906f0179a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36dd3ef03a57e1bd0265534ccd56293c2761c8db086e5661140c587775bccb38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee0665e7de509957fd907f6e48efbf1e3cef63f8329c7f0fa294ed8cb095f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9090b6f0088293f0ea8983fee7cde63bc386103e3361037a18d8f6cd47385671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445dbb3e35d13db9ec2e133be358f4458ed585324b808de998b1d2e89e91d11d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced7dc3b87f5f6473734553d5d494f43a7d2812b0f1aba7795a049b9c33cb749`.

Pinned Go 1.27.0 first returns a dot for empty input. Otherwise it
strips trailing native separators before computing the volume length
on the trimmed path, discards that prefix, then scans backwards for
the last native separator. The model follows the same order. It uses
the byte length of the modeled volume, so slash-to-backslash rewriting
in the Windows volume model does not alter the discarded prefix
length. The original leaf bytes are preserved, including dot and
parent components. A path reduced to no leaf returns the platform's
separator.

The author comparison checks 528 boundaries and 60,000 cases with
seeds 17, 2718 and 65537, plus 16 explicit Windows fixtures. The
independent control passed 16 host Go and 32 dual-profile Lean
fixtures, including trailing separators on device UNC roots and
leaves, drive-relative and nonletter drive cases, differing
backslash handling, raw dot and parent components, and malformed
and NUL bytes. Treating backslash as a separator on Unix and
cleaning before extracting the base each failed four cases.
Requiring drive letters on Windows failed two. Windows was checked
against pinned source and explicit Lean expectations, with native
Windows execution open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/base/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

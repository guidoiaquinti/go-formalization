# Independent review of `path/filepath.unixAbs`

**Verdict: FAITHFUL**

## Current revalidation

The proof skips the workdir delegate for an absolute input and preserves the supplied result or error for relative input. Native fixtures exercise both path classes. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `072fbec45497dbb0131e6a9661591e7755d7b8f877087850c92de886e17c87dc`

Previous evidence digest `ecf067b872e63f739954e35bff77e95720b36c7c755b1d3fcfb073687734d761`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8b146aefa0175c508c32e6a3285cce003d73d573014cab0173bb409edbbffaaf`.

## Independent review, 2026-11-28

Go cleans an absolute input before calling Getwd, or propagates a relative input's Getwd failure unchanged and joins a successful observation with the relative path. Lean proves each of those branches over the supplied outcome. The comparison covers 524 native boundaries and 60,000 samples from seeds 17, 2718 and 65537, plus 12 fixed model observations. The strengthened control passes six model fixtures. Eager Getwd, swallowing the error and skipping cleanup fail three, two and one cases respectively. The native deep-cwd probe confirms exact error propagation on two relative inputs and bypass of the error on an absolute input.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `bb750931b83362af19c56a10633da314025f3db86a03c0e0a5790d6e76fb9dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5532194009452969ea1fc1c7b23de1d79f1e343ca7297194638c308d0bb1fc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a8819302c6e09757dc647e10713f432683fcda3428dd8dc1986e53059ff4e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a61bfccdcb893a4d5e86355ce87bcc71e6ae5e6c80484ef3651c2aa8c9062fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457bdc0703056c8a5c8f5e484469819a4b0b45655c514772edd13d5764511326`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0004f32ced3646121e3dfc139df0bf3c71bd9546fc3965af673b631e3755f169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `749be7e0837f5fa365bea956c15b0415fa52b95b0e0d9e191e5d2adc53a5fc83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48ecc3311ca9b8a9de0b19b15d8e5e49259c28eef375c267eae62129f49593c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0693797021e7424aaa64470d4d3a72eb4650e3b9ed9c9b9b2823c3772e17323c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc964d112b0301038be88a1561f81480df6f8017a785f4eba2881fb9d7e6d977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c855c2da3deadc2f26392d4b7b8fbf9d63f093a92e757a7a6a7bd9df6d9206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c080a017205964c18176f0de7a5b005d2ce913fb7cd6f2ae777478bb6ffccc8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4627fae7e0af9b03166e26c20f239e8d5e902802bc0ff0b2cb72dfd18a7408c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `702e938548194387134b9944f7136f129b4e695535e4d1e3af1b85f7e038420f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d410d0c03565a584caaddd51f3dc1fdb565f65f67e503fb8d687e46b4a9bfc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a41bf7793b9e9b8144f9077fc157eda55bde078cc9126f38f56a49f4438a34da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de41ae23b64c5d7a84ef3dca1dc91e83396c5b28e7fc8d0a2515ad8852eb5b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0ee5f479140d1b5fba8f4f13bb96d615f226b6f3f9c5e7994fbfda8dd359afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827e886f20e289b72f61a93e18a3f9d2cce0a45037706e6357b8b6be4977c2a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43a21c16b753ed06b0334c3909202ef25bd893175905cfa22116736d944a39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea744ec750b7fb2fe54dc257737806120bedbe21ea4f33e9f6b8ae3cd9372b62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `176bc4be9d1b1d1d23dd8c39f2f8707048a99ea1168b7a0ad599921ab438445f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f248cdc59141de5d9753a76934893a6a55ebff224c0ae57439759e682196c194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350c989b90cfdf0edf331e796992d22bb32655f4498c76a11d63581cb8d916ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dad273811c08a024b5d33232cf334e8e5dc7f323c84e70832950c45530f747c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121a46093f2669aa4884887f57e6d7163718f57a135cca65bd2a246194693c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94189486db6094be412e7f091deebc3b53b7dcf8e6f418e2d67ee3482aeec4fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2064701c007ca943f363c5c40ee2896b9f89ca765e527300b98ef8fba386322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39974a2dd2ceed99ab9f4bd61c0e453c34aa7775494355857f85041e208de52e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d008a859af65b6c14d82be108b463dd0a402b367d97e86f5a95cda66a579cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5678a76e439753394c1d28c576b5c29dfeb5dff7e2e70cb1602dffccd6c0db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ead49a129ff89f63d98198985420f21f3ac0ac5c12dc92f0a982cd9cc47c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4567d17fd1afd463bf82e74102055ae1abe3993a883f21535b5ca1781862eabf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe93a96e3a7a5d876f2e1940c62824f562fa90be6ecd96ba4a8ef02533012b91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02dd7795127e0253cf91001613e93fe407938b140748c5b3adfd1a92f3a1192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2f4cd7a85267ab4a8894f0c6a9a5f93f9af6c6c94e6105eb62d8675c2840fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88669992264fe1fdc784311b7fb0d381054073fb7e04acfa647e37a1ab599e52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0fd23a8a5f4b08e002dc10e37037cc13dd0db81e57195c94388d0646b7f3857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36381692933be4156f9fc84f446b96535c85356923e4b939189e1753cead96a6`.

I traced Go 1.27.0 `src/path/filepath/path.go` through the private helper. An absolute path returns the platform's cleaned path immediately. Relative paths obtain the working directory and either join the two inputs or return the exact error with an empty path. The Lean representation supplies the working-directory outcome as a value and branches before evaluating it. The Windows profile is a model of the private helper with Windows path primitives, while the public Windows absolute-path API uses a separate platform body.

The author checked 524 native boundary paths and 60,000 sampled paths using seeds 17, 2718 and 65537, plus twelve fixed Lean profiles and error observations. Six further literal Lean fixtures verified raw malformed bytes, exact error bytes containing NUL, joining, Windows volume-relative input, and Plan 9 device paths. A Darwin-only bounded test subprocess entered 360 nested temporary path components and cleared `PWD` to cause a real `os.Getwd` failure. The pinned private helper returned the same error type and value for empty and malformed relative inputs, and cleaned a malformed absolute input successfully. Removing the working directory in a separate probe did not cause `Getwd` to fail on this host, so the control uses the depth limit.

Working-directory resolution is supplied to the Lean model. Native Windows, Plan 9 and other systems were not exercised by this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

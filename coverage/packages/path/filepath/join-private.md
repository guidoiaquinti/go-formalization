# Independent review of `path/filepath.join`

**Verdict: FAITHFUL**

## Current revalidation

The private join model applies the platform concatenation rules before cleanup and preserves all-empty behavior. Drive and separator branches are alternate-profile evidence. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `8c82de75140387b0cf547bbcaaaa0b65b6425f025b8605ba0bcfee8e1cc1f03b`

Previous evidence digest `bec1cecb26e5af9f978eb755d5b8dfd12cf9c1b0e61efc1c66e8c1ae80b98ac6`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `34348f2efbc7357711b4c5659301a5fddbd0ed7960c9a227571e1b85b07b2f00`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `aa48b5dac1022a56e64394010141081a2cadfa8f9653ad4297f14b32dd7729eb`.

## Independent review, 2026-11-28

The private Go overlay reaches the platform implementation directly. Lean distinguishes a native Windows trailing separator, a drive colon and the ordinary separator-insertion path, then cleans the nonempty result. The check covers 528 boundaries and 60,000 samples plus 16 modeled Windows cases. Literal drive and root-device fixtures reject unconditional separator insertion and omission of the device guard.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `f592bf83966aee236e033ff7542635c0cf6e52e2f8b76c56faef129867d6c202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b069f9fda9b8f25eef8b84ab6fd7b89e83dfed794a79dfe17107e04ce0acc4c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eefc7a34e6bea884315095d4ebae9b24a012ad74522a60abf36f3eb633da22a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a203117c83213cf4ec6a75904bf4c3b8792ef4df3ac233965ffe74419e3556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd6ad9292448a031d578bb9566990175084f3794888d9efbe3d7579f3a5c6f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d07a2203ebe872c8cf6a65265fee289a05569996a442b2cc5b18a3702f4dc622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b5778d9301dcf985acc92718001a0ff3cdeb706571c5426495a1ff324df2e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf42fea60e2c062376c23cdd628f2202a27779d8c76f052fcbb61b23469ebd5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b91d3ddf877838ab110d55773141778b0d17cb7a813ba8a184daa99cf44f636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af00885a6d517eb91a0c71c3013b47fc7ddae6c8be4fa1f53d1b4dd0c14e8d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b9478df285fb4382c0b115438e2e5f693f5db1abaeebde929dac5d75534c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d969e2c2f7b98834c9674f6bd0e4766da1f4fea1ce833e49523a2d77eee15a85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee62e8054d5441f95be24fb0ad7c87337144b9ef4f7da36eea88a922f86f163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d188d55f6d44b350f19253e3a6f10bf30a948b776193eedefedb4fa439036d66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d0f334f9c0f203e0c4092eec0d317262c6a2cbd596dec4dbcfd810c26d7cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c0d2a1028c598dcd5f5fb829f305e6cd118dfdac5c9d57ff91ffc427603b89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd4fafa970202c3863450e42529f7ce85662087e00593bac51044209dee5e2ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794ae221026e4eb83521c294bc02923040a006d94bcc02d9c7346c215620e8b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a172718b18db38046284fc9bd02367a7b32ba44a0424e80f8436233be1d6ce5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fadd4e1531b86b331f0296dd9fc7debdd8688ccd138ce338a1bb9ec5caf717a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac9ca1d1fb7a2778647d9822116833a0d497be6389cd08ec2aca57dc8fea0308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4f8810b286b0a864061b612d230abc25d90c290c5fb8171e8c57aaa80772c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e229e529991d71f5ab09f68d5aae1acf9d6e51e4cf9d2a66174a572afc26142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4ffa2083decfda360039beff840e65914c4f5efc3d88aac5aaba03c06723e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a739992f5c2cd273b084b88dfc1a49ee320c71a122bbe0dc8bfcc20b2a523b67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e4a5d01b3b6c1a890f97894db95cfb5b7b03a0dbf06ab590df359b107df803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef3f1b3f9792ae16486c124f7a0779f83eaf1bc29f1c4bcf5189e310f91b83b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebd1555d945f9484a5e78cde2779525471e2a9fb6083e45994ed5bc6c467d266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd16c4ecbb1c29044a0d75dd516f2c1cac13de0ca5de8ec6e970e63d4e9df426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9338bc06bdecd8ed0b55f262ef64d0ff0b92b78b331b6e4de852ce93d5de7138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5815ae2e7999430721fd1f00a522368946d28e3be64cc4b77b8a0fc7f1ed8be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18af2a23fd63a5a7abbc023a629d859565363e775207e4bbb94201bd71d38a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae100b706c8f07fbdf0ce98ea7e44f65469886c342e002fdf8b6e0c452eb0e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eef22760a60cbf93cd7a18b4d1f0e58219508e4d87ebaeb66b2a004c3de2c30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01904837d8356a7fd473d5ae70a0b23fcdfa21679cd25b5090526b6136c8f554`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce10188b6e7baf5f2e001000da5c8845ee945632d2f0ec767baf8b41d2c416c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `858bf58dc153afe693583f8137ff0dd24c8c2b8737f2c67095bc4b8aeb84bb4e`.

Reviewed e5a73b3 against Go 1.27.0. The private implementations match the model shared with the public wrapper. Unix and Plan 9 select the first nonempty element, combine the suffix with slash separators, and lexically clean the combined path. Windows strips leading separator bytes after an existing separator, retains relative concatenation after a drive colon, and guards a separator-only root before a complete double-question-mark component. Windows Clean preserves its pinned behavior when stale allocated bytes trigger a prefix guard.

The runnable control calls the actual private function in pinned Go and checks 13 fixed native results and 26 Lean profile rows. It covers true UNC input versus adjacent separators, drive-relative and drive-rooted forms, special device-prefix handling, empty lists, malformed bytes, and inherited stale-colon cleanup. Inserting a separator unconditionally after a drive colon and omitting the complete device guard both disagree with fixed witnesses.

The portable extracted Windows Join and Clean helpers agreed with the private Lean executor on 60,012 cases, including 12 fixed cases and 20,000 generated element lists for each seed 17, 2718, and 65537. The independent author replay also passed 528 native boundaries, 60,000 native samples, and 16 fixed Windows profile cases. Native Windows and Plan 9 execution remain outside the local matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/join-private/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

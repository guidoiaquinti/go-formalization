# Independent review of `path/filepath.VolumeName`

**Verdict: FAITHFUL**

## Current revalidation

The source supplies a raw prefix from the platform volume scan before normalizing its separators. Alternate profiles distinguish drives, devices and UNC volumes. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `89abf642770cd571468f630b6bb4b8d6b1b25abf4023e6142741c355dfbca23c`

Previous evidence digest `02f24cfd3071e5fc9f5cdb068b1bb9fa264153711aa6e14d1a7fbf645820c61e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `ac557a4f15262999d09cf7730ab2cdd93607da19e58afdfd1bbd483fef18e68a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `bf75a360d819df4071b5809f7991a58f242d7284062ab905a4be40f54228dac9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b9860b5dd60509e7aefd5294783cfcb793c7735052e0e7728bfaf9336b4cecf6`.

## Independent review, 2026-11-28

The delegated Go routine yields no volume on Unix. On Windows it recognizes the byte-colon drive case first, then case-folded device and UNC branches and rejection of a parent component within the selected multi-component volume. Lean keeps that ordering and normalizes via FromSlash. The comparison checked 534 boundaries and 60,000 seeded paths. Restricting drive letters, accepting parent volumes and retaining slashes failed three, three and eleven modeled-profile controls.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `b0403abef231b1dd20b8de580723760e87486e4c69e02561aeb1102b0c393cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8bb791f799c57bfb9e98ad48757ede67ce34895a87bce5ae3e16e874784b7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd7977f4b9609ab2a2fead824dbd960ad26d50e8d625415b51d158cf70d415c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af385637216feeaf6b17f826755699e358cb9e040ed452aa04a7cf080bc29dc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ec56257a3ffa740ca5f7f1159971cbac6858499fdcfd08f57185a17537d533`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51349fce814f752852ccd9bab4e7693def134016584ce9d297ecbafd01a42566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40a429fa058a87c32728bcefbe4ab44f8c43de853d41fbee466791e5e0576dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5869527d2244e374318c810d24549d851b54865bacc9ef1986ea978db5e60de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8a4ad19c7574a0f22bb9b15c9fc939043035dc3d3d15fbce694b564adb96ce0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff6cad4c58448d9a7faeb7bbdbfcb335a6d60ac1e13af411d5c62a5899d44a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec181011e2d290ddd8e1a73c21365e372d83ae53e1b23f6778b08fed2dca70be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4810662e7956805662ed8a93873b9d57ca7c991961112142c835047cec593bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4cad68dbf60b1fe1a00368960df3970c46751d8d27ac8bd9b6e71b5184d69fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc676bd19bf255ee6df31db50c0a6761bc2340f45b803a91dd487a87a937c563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14e4c842f98567009ef355eff50758a722b509829dd9d6e2519247e79b04ba34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0475973e43c5ac613869b3eabfd05118d86597c4f21905672fd1fd1eac2244d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f549937f0ff5d77f83fc59e9ad8ab8cc9f80f39889c6f7483971cb6ad548b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aebc7e399181854524e66a05eac9c3fe08a88886486df407529a583237c8011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7256ccbdb6b783fc73bc670907b1062e556850d994b227bdd162f644fb49b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81badbf7c2d3d662112ef26e25d2cc0b8f7b909f643e4da6545db4d752f26d43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b708fa66bffa3a4dfabb75b0721ce1095bdae259f9410d26103d56758b81447b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754595cc787afb0c58cb9c0d4d679027d030164d669c5bcf758f005f2fae173c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa5a783d3ea3a9011c4fdf4bff70116989ac516885fa40c85674e8b518fe7e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cde990a27a172bbf0544879013a19ab04ac5babdce5e8fd54dffb5d4e066fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de832c1c7bcb214381e33e6db1e9f41b8cea8b39e541a6041c4604c32b50581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4028e7d10861e4671b9dd1bd6d0854f51379a5213757c37baf386688044211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ed075e817e99415ab85df1986872579bb045b494783f569c10c95864a4a0ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edb1a3f2bed523d7936580f64c38caa882444af7bcc3224640a3176b66dd7df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1736ec3ff00be34e6d7fb4b3d1a4e5c719c33e2d8a44390ef6ba256d0d4f12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `392611c30eaa26043e378136b98d4e229744a33ac69a9821a7df491bb890dbdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff160d1f30fc33d9db8d32270976036d3c65205b766e2210a1b35cbf111796e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43be190952f1fa1bffbd0a0e56bd3a76f483a3e79bb8ac6c134fce5f01f28e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81328794f3bf5ec6f291a1dafebde9e42126a37fc621aa642178fee075f74a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7fe19de8bb1d3f8a3334fa7482326dd895340d393738746104366c6042eee85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `365bbf65938b8cb2ea42aea2ef9033b5f4f9ebaed4776556a05a688d90f39a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24159daf41b96eb4a9f00f9205c662901aeacca497c3c69821238da315fc323e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18c312b51ee8693eecb189f5df490fb2b4ad4623358266d8913b50cc369fe65a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4656387dbea65b0f8e5d1ba1ff63cdbca43a11301b4529a23f54e7b7dc63bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4297e03ac178b2c64a7ffa7281974d6af0a52d2adaf7078be6444bb1d6b64467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d20243e79e5b814c59f65a514f46b3ca87a3dccac78095a1bdd4d70dd04f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5982e121ba1806d510b8b6fc08914c1dbaaa47c58c0c27d534b866606059664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82c815c8b0e511c3e0b5031e36d9cf25af6960f2afc5f35b7d6993620c0123d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51aa90e68ccfd27e0ac81216d006966c39fc32aa7fae029245f026d5a76f931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56f8bdb8043c50a62696a121fb2cb45fc752c804ee5351cee9ed3bb573e08fd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c95a7753ecfeaad4746005b56b3730e23283f3ceddbcf1b28e16a265dc8839f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6759d29dbd74c89df4039a2e517c58de677be1a5f756e52b5a04c05b6c3f2dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc23cb189108d153b771e9200bc932d57f464238676ee28a0fa8b7510074e0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab89bafce6003cd22cc862640e669f37460d6c15e23dfe74d4e1b64d399f2ddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3110858cd24b3b86e398e8805d6f771a83372c7ac0a87c20b1dec78e66616d`.

Pinned Go 1.27.0 returns the empty string on non-Windows systems.
The Windows source first accepts any byte followed by a colon.
It then checks device prefixes using ASCII case and equivalent
separator bytes, or a leading UNC separator pair, and selects the
specified volume components. Device UNC recognition requires a
component boundary. The Windows validity check excludes an exact
parent component inside the volume length. A parent outside that
span does not affect the result. The wrapper converts slash to
backslash while preserving other raw bytes.

The author comparison checks 534 boundaries and 60,000 sampled
paths with seeds 17, 2718 and 65537. The independent control passed
20 fixed native and two-profile Lean cases. They include nonletter
and malformed drive bytes, mixed and repeated separators, device
and UNC prefixes, case-folded UNC and a nonmatching continuation,
parent versus longer dot components, and embedded NUL. Enforcing
drive letters, allowing parent volumes and keeping raw slashes
failed 3, 3 and 11 fixtures respectively. Native Go ran on
darwin/arm64. Windows was checked by pinned source, explicit
expected volumes and Lean. Native Windows execution remains open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/volume-name/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

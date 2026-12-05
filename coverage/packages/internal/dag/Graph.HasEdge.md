# Independent review of `internal/dag.Graph.HasEdge`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source returns the stored Boolean value. A temporary copy of pinned Go using only key presence failed the native false-edge fixture.

Evidence SHA-256: `b625f8579a6a660a65fcdb8bf9624f6a92d239a1163de6aa6ca393f38dfad142`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `97c13ab954283aca05f9958e7ff6d133000e1b88684aadcc45c60d3d90a15a49`.


## Current independent review

The theorem separates nil receiver panic from missing and nil rows, and requires a present destination with value true. The control uses one explicitly false and one true entry and distinguishes returning key presence alone.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 492 lookup states. The native comparison (`go run ./difftest/internal/dag/graph-hasedge`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/HasEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-hasedge/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control distinguished a false edge from an absent entry and a true edge.

[Model](../../../../lean/GoLean/Internal/Dag/HasEdge.lean) · [Comparison](../../../../difftest/internal/dag/graph-hasedge/check.go)

Previous evidence digest `95b88b50dfcfb2899d481d6632eb08995e09f2ee05ea821b265cd9b74920d187`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6e3b2d9cdfbbca9a2409fcec59c329650064429ccb56c6ae9374b37e9a700c6f`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `caf5a137812cf3826a8cb01c30b29b5e7b5c3dbdb3e5d6328264ea6a2c75d753`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `c3c0f98dbce72cd0a92402fada82dad7ce08696bc6afaefd942de664c530d36d`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `d4d1bcd8bd6dda67c223546a8c27a7b65c69ab893e8be8ef5f164dfeaab45e98`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `afa4c41480ee7d82c9fce73cf8e9c7481962a2c44f8e0754bffd3aea6585d3de`.

## Independent review, 2026-11-28

Go requires a non-nil inner row and reads the destination with a false default. Lean proves the result is true exactly for a stored true value and separately preserves the nil receiver panic. The control rejects a presence-only lookup for an explicit false entry.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 492 exhaustive two-key states. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `d3db70e4681b89d3fd7ecfd45a6c6215dff33b3f850b248cfd8e54989292249e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb7d0efccdf11d5af3f6b0237536c130ad07b0acfe0d8ada1bf786bc38b14669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8fed545e87641e52240fd08b6ddb643e0ddc596c3f41166166efa7dca54603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b8acebd54e7e60e7820a37103d726c0d8161f586a9904e583792fa45e488356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388f78dd48cc689092b92d9a6a92e4459d45529d5e88e325dc39fee2678f0f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6794c53505251fb7b558831120962921fe8742942d96c33ababf146e9886dec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed349f6308b38c333cc5163e254ace8dfbe596d9766095283196c3212cb4df8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e275cda75e065ba95f0216826659efbf7388ff73d3d025a681b9626c571520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b58c036475cf3b4649465356f2e3d275ed868c98355c410ef92fc8abff6b4c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4c332e943e8e091ea79887f21593ce65e0e64dc8a0e89a0584509abd6c87a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43e845a49c31aafb66295e93955b7791ca68c0b5727f8dec4caf45f73ad49e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9719b93ca6a8741e0a4ec9b8195acc7b01f77397bd34182ec368bd60841f02d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d4aae7c9e60c32ea9354471d7ec80dee31bf17134286d34caed9a1c5c3efa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20e5e92288b49472be1f548aff16db36533a49fc1ee164d9d2216a901fd91031`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6443cfe606b4cdc6e083ae6b410335aad0733b50d5259c5b4ab8a1e5b31e21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f03bf0ef53bc974266885d32ef79cc20204c50a8ce5cdbe34da284c46de730ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746dfc9d141ae0bd4ca2aea4af2af4f310365670cf38fd902774efcdf9a6db3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec0329fe529a775e51913f2890db67bd03c43812df9f19f7e27500580af0ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98cdf44b21f10ba1951bd761417418ea6e84973c5f425c367fe2eb8c6957a56a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cea1e846960850def53ff0766345e20f792ccea1c599f082c97205fb9fffbae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da69ab533ace0d613e52b0df5132de82c075f99e7e83c1f4392642728c2aa985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b3af9e8245537bc29b1286f6f8501524cdbd52dfec65ff6a994b560edee4a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab1d9edf135186c731ff2af14631eb003213d988aa7e5c3c86b4ac21c71e70c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `138fb3379ec6001900931c8d3f77dff949ac78e98f11f9b7f511501356b81a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19bb1ca82519eeda9fb519ffc507a97c4a96e525f2262f44c5c811d81b1c94ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5f5e6db3b8bcf4cef66b308fb9670524cb5cd7831364d7bb23ed76edb1983f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `707f2df95b4a5a9afc46b9492bc5b81e659569c3f85f93e2061a1bcaaea61c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de87db14f76359996241e44eb69f49d1c56444d1cb4f9bb65dc45d3018388c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fc133a0f12607d84abb4f6a8cc635ffff2f5e46f8bf587616cb16b3f2bc043b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c48100f083b10fb15583a837f1a3806020fb0311a790512ae18c387d16809f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf6453d45c64d642a79396f15ccb11d9a9bdbacb7852fcbfded48d4a3f71813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4402e5658db6f1f89b9196134e6b7b45b1cdb2a5a194f17b6677a6fa1260fbcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571b97749c921130686633500d956830b7d2fabd52fb1c226301b5a1179ec6ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93fec6b91870897b7d7b7618c8a59bf7d52cd4c37377c8ce6778942253d21af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9751aa6b16c5e358a48741b1022c13d404667ffc0bd516566870dc73d3c1d270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a866300fbd6f1146af5eb7dea918013119f8a36ec59088fa36407eb5fc3c864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c5c1245926e2d6a07ccc5f5297aa1c4ba42dbdba01118f45e0ab171ac8b8829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97302df7f8cb5f252e604741fb3877496dd7c71bd56732b38c4317f9b362a00c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8552e46ee56737353f36a96c3430ede860a593c6afb25a67b5586bdc462b03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4825ccea167d67af579947e5e74ada81181cc01a95462d18de3fc1afe16c5637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5add1f4d9ac4e5f6d25e53edf790ec9082765f07b6418061e58e82766bca4aaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7018b95a180ad12ad4be69568937db0d632b5b763616045ba79cda997a20e3ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b10a0b70378ead9d486e2be32799b668be6c209305586b527d685cb1c65d0c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07508d264485c7c2a12e886a76bb1472ee2101995e30a6d848abf99b5c37cd30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e4d81fd74b0a19bfbfbcc71b26b0b02c23e8534c49a28635a0c4f414725efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `615300fbbb7637dc913b6edd403140a9d9ce48a9ee0498b0da50fd0234238bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04cec073429cc4df66ec7db649d9d523064b9a6dec5f1ce1a04def95e3718d38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2a13e05e54f39169623254cc4cff20c9c7e979962d3cdb4f39e206e7b3c6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08fcbb44583ab0a30d25fed10c936a83829ca8bba41c901edd270764f4b52540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c35073008ad8a988974f8e292380f3464f814b376dc17a2269b3c39eb16f144a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c19e366695020982a3101e29c95e67dce42da4f359f3e8ec7a503a4ca2480b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c0be75503db93f11a34a395ec2982b9c9bfab44ce46a9a79fa95556e29be70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea09f811d46f1a95f2fac535fae040d0798bc6eb2cfaa81f942b6da16a8d2931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6905b94062c46fa28a4497eb6e7f6255b1ef96def216f8f8234ddb8938641d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384f7ec272cc19c86e4998adf18b0637ad43647610392942ea726e66367789e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `834ef8b1f428898789640c41c79d7a66d1db25284aa8cea3abdfad115cd13be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f801c99342304d4406751149dbbf1bcc1c76073cb4343d4225fc35574626bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4edb4acca8fb327900ace2a1efcc26e64ad4e4415b442338ab279df5dbb9653b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0ad6cfe9dfa9bb327146cbd93fc0fa8b0de69cdc9cb2700da4528444eb4ca1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934124238395692efc768e3945c6d871f5e17601a7bc6add8c89a5f42eec182d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e7a52e2450ea69b54df8c376573504802474899c725349f52a85f220efcd72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44ec8417201e26b6119196fd0ae7c3ef93a7391887c8393592ad15c35495c2a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5055975ac125515dd00e3124ad32b56cc8df539e08f4a090b0e1ccbbb8bc00b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff93cb71434926779f8eebe4fd9fa1d22897025e5c6465a3365d711d07053f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d213b96d78bbd9d292706f4ffdf24af60daabfb3e5c5d3f683e7901ade376fc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f525f60db4f0cd9532860b2cfce79ab56f2c179acfd2504d7aed7e8f3267a389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ae67d8feae13e44327a2df5c47b1d8ff6fa32b4bee3bf8fc3ca6c0a2bbc844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91cc39a3035001721bcc904c6271fc2e68e7f7a1d5a2fb784d60be9dea88e6e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `952af196d63bca23adc10e07eb5f07074b45d77aa24d635e6bac10489f949a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b1a7f64bb1bb10cc7c4e96943b44fd99dbf30aae64d0d7b4ec20e980bf6a1f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fea1ca60d8961df5ea7dfc2af5b6aef4c83366bd730f2a8641640c05965466b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40bcee67bfec2e4f1bd5506e4b4698513e944dc827b378160d4d958818796e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c617cf9368169b1c7dccf74893a305933c31b000b347b0bcd0e31a3110a98b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12a61257af2e2331ff0acc3de0dd18af82fea50836b5c7f5fe354e514cf29e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33e5efe2766e113a08fd1470b7f82a3cf9327155ab20524cc966629a5656105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896401f22928e3b46260d8ab1b6d03998fae62946c926956c5dd5614b53ce607`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9fb92dda918b14057939c357b5ab77e03a8d029c7ced836e8e484f9e74b61a4c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `798bc0861b27b1a03f161573785d6ddf2b2ca5d56e53c63d5b5db0df4f6caf35`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7d52671eb7459241a3d790bec145c21ae4042b7d89ed3b2fab3259cad4a20e7d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `aaa02b8a6ba182ed490081746e17181c9c7f1c0b374a89a770b361c1d4a5a426`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b3a9d4eff4b0676e3c6fa9b0b0d912ac9035e81040a71e6edd5894bc30a0666`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5496c7c58c76e14cf58cc47bac092a8e10c2e6d32f0bb0e33c197850153e0505`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e67e882817e6d015bd0b0f1c3c2a564d087d6d851496b5c76f6471eaf45f2ab7`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2873a756b43fda8a716a6365eec8673a216c3857706e50fad303bc148da2c4ec`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0285a47f8f69fbc9d1f4773bdddd472f9b7b3a0fcec0e55cfbb05d3c2b432d16`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3d0a9e79160f9e6214e40f45d38190b69a0e89b6bad3482e7dfc8c0a9b398c34`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `33bff8c3a1791175a9bc971bcc0f409e17a278c4c15572d0c4299bcfec13344a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `83bb2645fd453e8b8547983ea8337751f68c00397b82805ec7b7f81df3d8b888`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36a8e47d4b39fdfb59258aef395b7ce378bd4f98bba1c885042f8c1015a7f8d6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ecb05c9c4e2e4e33513cedbab152adf6bb0aa4cf051398d268308986873045ab`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `60e730e601e465ab49d7f24b136644960634c24f2b81e142a92d19ad7351f66d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8ebfdfd78d4a569c43602e3ad718559fb693714adbc2e8cefbde2e67762b4314`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `865ff7e0615c195304943a3591eea800d92f6646809851862fce0586605865e9`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a0425a9db137547e2825bbba5215a2c7d03addc9539c4ea74f0f23c1294deeb7`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14bd49783a1b7ef6514c4eda329756eca15e6f93a2ed5d98e86d94aa650f7951`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `338e67fba92e1bee289ded1489e4e084273834a0c05226be690e138601eca091`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `586746efd8927f23f5659a4d8bcb0ff163b5eb5244f62a84aaa4d4f5fb6f40dd`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b01d7f83dd783cf7cd698c5b5a9b60a390d6c9fd254e7f161bdfc7ffd4ee7a3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `66146d1fc2da11d609b410471e39fad410d1fca1810185b548229e2413a2a046`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69a50961b4c5a75216d31390a3023898a6c970175767f8d5e7ce6daf05e28fdf`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6d6b50f2f0860f5236330a02d66dec95a4dce6522b988dc4bb9a4e1aeab5c053`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4fc56dd4449c319adbf9a65ece9c6365961d0f31052a578b299c9987b6697264`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `98db5d49aa9c3be20c6e77f984df037a45b38af21e6e2ac67c807aae15b04de2`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cbe7f61c50f9d8832e97cf9ffae5e89d371c813400e0d76c44a34419cd86f83`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9be4780d938efac1341691b2ad19ceae99fd9ccc67d41ceb33f50ec0da39255f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c5d971d9890dd8bc6b1c81e1b48a5ed7fac77d9526f88d32070fdf97823c87e`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `590fbb026599fa51ca9e0dff209c04e6798e86135058a3f35297033caad97e75`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ebfb50640b235fdc1a74866b1d61f660d50dd4079b76ac610d1e96c71a8d76a4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `95a735ae954a84812d2f58b73b0aec00c063c3ba1c361a717eeea44e3040f18a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cf65c5cb220c178fccee36827014865ce465560fddde4e4ca356179c44aa5bad`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6c44c7d030d85d5dbb60e6d76addd4d26e6d16a8ad2fc98357a006670dd36640`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e06c32397d048a1ca95e21721e57574c32cf0e838eaa0d5866c4778138c21cd7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bcf12bd8679c1342077354e8f49d69864784b216815b253fc57f093f420c912e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `415239595b7570ba07491abb156879c133ba02d056dc6dcb0eb2109164549241`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `58fcfac1ab8ea60f67429662fcafaa1e3cd1259e9639fb5c42fdeb6233de2e5e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a7f40e9003ebba9929d753638eea44fd269ffd7ca027a1d9ee0f2981bd356b1f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a411e967649f1dd6bf9e042c5ca308d1eac615647997c58faf8a38fde1adbdd2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `856344af1ebdf59620c2a2a05bfce7baa940f377cdb2c8e734174682918fb45c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `61e1f801659fbf4354ba0015af8c0134c818745d625df7deab98ec443061b4a3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `65a5f60c02aa0acf44f4c741be0bea5958d3705a0a05f91caaaca2f7807b165e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `2b8f547e392561bf706582dadfbc27fa9f3be69236c5ac86f909d202d0df845d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `812bd584f720e8874ec39f22f10e303f4bfa308e839e4689f7126c11372f78c3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a5f3076cdbff4fd0b5e0ef749584245bbdecb5ee99a41b41c0201123b850b637`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `54a7a22c08fbb57878e4f6d5ce6f4baa0fc75f9af811d94ba35632d0a7b0e2c6`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `c65475307d21124f0868c64ac1be2b9845e9d56795915a330a739ccffb3ed043`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5c971c00b6e5ced41f0a65c3ce1ab6d614ef48c78aa382aedfcd3adee11e1298`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `68a4f3e23ca0a17a2f166c4902f81e1cf8c323886af3c0b92cc9d5dbdc5bee89`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ce871ef5c76b28745024f02f7e886d4758252b480df15de2142890c648e50dbc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `431073f55d8a1114a0b6daef49cb6fb68c5f9474d5b8c4594b61d06c8ab8a9f4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0b341e9febdc71382b13b3ce5741f5193a243027959c355067ac0743ca8e44d1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ab7360cb527bdc632a63770a5cc7f39c7ca5805152796e11bb7c537f63f368cc`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `824eb68572597b766668f323b347630851cc9c322a9b82641c413facefbb0632`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `34b1846d46907b0068e0f969bd2cbe0ffb8218ea8885b040cc8acc160fef2f9f`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `df2257476ccdcb415a57f5606a99c44e58fac0f12b496d397139a5dc0135b03d`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model checks for a non-nil row and then reads its Boolean value with the Go zero default. The theorem characterizes a true result by an explicitly true entry. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L79-L81)

Pinned Go and Lean agreed on 492 representative lookup states on Go 1.27.0, darwin/arm64. A false-valued entry exists in the row but fails the lookup predicate. The key-presence-only mutant returns true and fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `7496a50c215562ab6de5458aeb67a0f29fd17e092c532589c9765f4c982a43a0`.

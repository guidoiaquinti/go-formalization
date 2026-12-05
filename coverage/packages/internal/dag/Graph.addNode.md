# Independent review of `internal/dag.Graph.addNode`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source checks duplicate membership before writing and orders rank assignment, node append, then row allocation. The control checks the surviving rank and node writes after the final nil-map panic.

Evidence SHA-256: `6dfd338c20dd318281eb823b6bf4b31d9a40e5d896fb791e88edf4470a93d235`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `cf43f0b78e4affcac911e88b3a35f1e7f703b0f4eaa708ac02a30cebe257e74a`.


## Current independent review

The theorem checks existing label rejection, rank assignment from the old node length, append, and the replacement of the new label row with an empty map. It also checks the partially updated state on an edges-map panic. The native control distinguishes an off-by-one rank and checks that byLabel and Nodes retain writes before the panic.

Go 1.27.0 on darwin/arm64 agreed with the compiled Lean evidence on 100 boundaries and 60,000 samples. The sampled cases used seeds 17, 2718, and 65537. The native comparison (`go run ./difftest/internal/dag/graph-addnode`) and the independent control (`go run ./difftest/internal/dag/review`) both passed. [Model](../../../../lean/GoLean/Internal/Dag/AddNode.lean) · [Comparison](../../../../difftest/internal/dag/graph-addnode/check.go) · [Reviewer control](../../../../difftest/internal/dag/review/main.go)


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked duplicate handling and the writes retained after a nil-map panic.

[Model](../../../../lean/GoLean/Internal/Dag/AddNode.lean) · [Comparison](../../../../difftest/internal/dag/graph-addnode/check.go)

Previous evidence digest `cbc78621c0417d8b77e3e7db330b274fec45c558d273ac45123cf60050093c4a`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `6213822e530aca25c2a3cfe422c7d6027be653def27adbe807c6c19a12aebf53`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0bba843e1101fdb443ca37a944b146d1a34fde13cd360249898b7ce504d8c46e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `04be53d4793a67ebc5c83650c34b75f83d781bb0670fc624f8069dc67fc2c59a`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `3aaa8d61a4a3a51f1a8def5cfdfe34db8d339ffbd1909a11e32062797735c6e8`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `3d2b1f598b3b8f9a0ef7306f8415f34463e95ac1cd5ad898b9404ce9357d28ab`.

## Independent review, 2026-11-28

Go checks duplicate rank, assigns the prior node count, appends the node, then writes a new row. Lean captures each nil-map stopping point and preserves the rank and append if the row write fails. The control rejects a rank based on the new count and checks that partial writes survive the nil-map panic.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 100 boundary states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `f8bdc938482766ea3174e02777679f340df2b2696792936990787c504ede75c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031e796f90d635db6a19fc4761acccac70f452429908496a4326124d8b4db994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a2bed3d200ac4cd036ad8ebe723184a7722bfc0be4f0d413b7da768f8689183`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b04e27227123a0fe48dcce3adc52a826b24f87ae121c87b9012227462426c834`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d058b107d04a2de09bdd739da37c8bd6ac5c9c172303cf4d9ec4e49dd1383520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a28c5187d6658b9ae03c11d84554799765e7fb9d813335e9f1a385bcc96c3dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107471303fb192cff613c3477dfac0f84178af248454d3296f4691fd3af21395`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338fa83e7115ae59c07f1a98ac73091704f4813407a7f5b63e0387add875d05e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6e186f37013a733bb4077a63fd73d3e0e135dd46fcb34823222d4b343071d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc60387886c10500f38fd0ec8e830de850003e6fc5aa266d3a242cf9c04eecb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69bdb65caaea21e3a79ef0ad5ab3f2d0a5778aab50adf735825f2c4d56aa1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de179396de1fa0926bddd06abe8e17b45126ba9575a64086e12464fe4aa08650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b4ff5db8b4a91f17d52f62a1cf3c57a7d08ab6a6d7c8ed7a222263b047c7c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c075f875b6d9838396635cd063edb05cd903dd17ea35aacb9c34edee3f5b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6028cac07673cdeda76fcaf740d19cd46b459feaa9ac4c181f086e5bd9e81d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67ecd8fff2a2a5a5128828bab50f03533382ce4a2c2d95ed63ea38678537d386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b8aab96e4827999d84923dfe31acf602a0bd5f5a6479e01e2bf39b1c54df3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0862c9827bc66221277eaa28b5c4e2a72698e03a3047141b3f0b7feba8ba0dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2822edaad694e233595a13c081c99684067205ed0de500503b57c9f92009b224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2241e1cb3a5e031c3fda76140b7bfd5ba761db0b361b40213b2f08b1ab068c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec95ff78d3102cb5d6d79edb2011260c4b539e38b46c75e2d1fbe783a6891490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5840337a46e2ce473bf3400e18b3a33b93668e88a8858e047d0eb4716de56ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b5fe0d94e802b27cd1f35e0a843647e20a4af92c1f845e382380ce1c0fa81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910d7de9627a724c7a2c55b05b32061479b35c0c74db2b473ceb108e09b35980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80c5259a9b6627801b759566b2c8486b9f9d2be9c394319e607a7f9f951bd95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838bd14257477f3711ac5fe6eb23436bcf7838c6043af0fd7dd38eb08699eba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08a843035e10b569e44e93ab683b48d00b61edba660018248bfaa9b6f2104f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb913b57c336d054bc603a3f5dcc9fc4167a7fcb63baa54a9bf288e2d11eeb4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eaab6f7eb94e652804d75972a1937c33595405c9612c79337334ebe84367521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98b75c1bc674208cfe7e7f99eb035a964fbf5f85d400a7f1aa6d104b0763645`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83fce665641ff7d19934e06e7d4d8864dc8de2a6cbaa02a6d05162e591e976e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d31f1a7a6c34fde9cad13b51f3aca8bfaa24bdf2b1a34aa73a4f56345c31de9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `897230d3b5889a9d8ccaf89db82940b27e021622acfb5ce462b441a8162d509b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b0ce2d55ec24674865fd34e8e6bb9e7c291849c570cbff229f89786ae0e776d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3dedcf80c9cfb7d8dcad7449093968c51372dc5cf9c7a9c41a6c93e278467bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9358f29c9254801ce340c8e5d897486e4f6c8a3f797ded274209ce3e039bfaba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893b32fba78b62453abb8a864a4b012724bd7294f96209f8cfedd9f371cb5803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9421fde7fdbdd19aca5e94e82bf592a3eca79457150b1f4cc75d22e2397f237a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8120ac1afd6dbd25ec63f5bb124800a9e64dc9b675daad0053247394db7da5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025b51f363d5c68bf96cd124a38e77a0fe3fce3216a674bcdc79513b2b62e3cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2bb08ea7a9dae0195b7716abee6f5cce99ce800c392867bf0a596f23a3dafc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `109c992717cb24eaad59687047e68692c1cdb7d7c5aaaf69933d191fb5fc155b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7f96304feb8a27f4d02efe6d8851a6757d5500218db262a55c7e8279ad2eb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbfd76851a921c2c7a577adbc782f2a47b491e2db108a980dc27b362fcc2f492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1c9a5ee51a7dd53a7fbb3e229a9b3e4103120cb20313714317259bab869cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32cff47e70b2a0a20d1a436a8c5a0717c9b1086a43dea1b7df512dde87cf855f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e947909162ecbb64608f36f661d7060eafd147bb5c0652c6d482d31a38e6e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eba08712be122e3f98601964f06b0c2efdf30ce1cfca801d67d157854082712d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32efcff9cf3a54cf8aec3f18f2b3a7e31bccb6ad93a6f6f5060afd36d33df18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b3986577a93aec39892c48b64f39a2a9118121ebaeb6329454980d6af4f7279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20c9b2ecf91f5dc311059741422a85e3ac7dc27a44c620364d1fd7781e321bac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef06876eeb8b4ece1a7a88422e39eeb1cacd03916fcb8e61970e8ff563e1f88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db8824ed4fef2b8a492aa86623ed082ab4c861ea6956a8ee05a3b3145b9874a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc273cbd0cdbace27a11044381a1f1fac98f361669d4d7191bbc95ff8b02c27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a38613b7163a043d37be315d7a8311e83ab8938f350988c289504f178af7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15bc160cd205a11cf6de410d2b5e274cd74ffd3589c490f4500489ab3df12636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c75335e444ed9698c8fe0b61644bfcece19cda3562f2137b10a204bb0118419c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ca17bdacb6e9df0503951fc25c96784ebcbf5a7e17965c3404939746a47af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca6c525ffe3dda849af7ae97cf63efc2d9f8a25abaee7bee3d4f670b01e50c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d573b56918fe9fd1ffc8356107d22a3a46c44e04aa4630b904ca77d679ba86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ac767b16c6d5d059f327cdbf01052e2de8acbbf6aaf0486e31264cd9cdaa34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `307b1c346f5426b300b3cf452c78edefda37bcc0be933c7f46b685bb7bdbecff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ff1661093db9d10cb087aeb50721390add1165f01bb2be8bd6bac6d3a616313`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d57ac75e01a32369824c8d7dff486e512938ba8accb8cc59b7f553be27d872b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5992407f2eb2638a82119e7cfaf0a5f24a15fa322e5349f705357853f28e65c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7bfe45dda1866ef289c09a527179b606b57e778523e4e473a35b356873bff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61de49efc0cbac6fa3e80681d6d08e82a59ff4d8184e21375daa9dbc22d767bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1a4f946fade4508ab1ee2e88b02b3e4076822d5769ef2f51c73d95918bbc949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daab3c7cb08a9181e6a1a0585e75b222ef8aeb4529d435c717ecee28190e2905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c12f8cfb42377c5840c04b2891ac9bb92afde5f7081c1ca93133226ff05faaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54108eb07f0ff579c660e5ff2b0c1e9d043d760825ef1e3011c5c1c6a9ab060e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd19172003d4a6ec9c3bf21971e9ec390a6e6a1ea7264742460bc7d116e78806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c2da9b1d3a138872f4cec040f2cf646e12970555c16224315747696536decd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c24cf6c8883b255881fca41245ef459fbfce58b8c03817c7adca5ea2fd24e897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa845c6c1429be5236d314f4c94fe7feb7e46f3a8ec769b953e813a5832aed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afdc4ef94a659186e0536ab62405672f074051589450a50a5020267a09bc4a58`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `02fa1ee885da1ea7f3856f60159575404343611fcf3bd7c159102b8cfc700093`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `572999ab4765e755dd9836fddc75d0d26e73a48df0242ce015f3bbbfc9f32cb3`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `84249bee976b3a526201b072ca826ef9c5a427ef7e353e171f8384513854e6fc`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d03ae8c9322be225f0ac6a05696491ff963f71e7b429440068966172f1ceaed5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7ebbc13002c9a78d0877b428e1b1583bbabbc400cec2a4eaee90425fcc0052cb`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f711e615367d21b6b4981b889a98a2e286737a80f6e942f077af9ae5baea4eb1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e6c7b5cfd51b916284c151d2377bf75cac74ee4fabf5f7c18948a0f797ec34f0`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28bddc8d2234cb507247fd456e89b367164f574833a8850ffa55e464cdc2e173`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f754c27f64814485b6106624c7678725d46a5aba5932155d0bf73473785b0c78`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `38d4f6f6a7100a72c3e77ac94d9ea7c106631edc7438ac443d6e1d47e3c49228`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `70c96ec1733577d9db35bc06e4b6edb279d5595788e1198d4b0c4b0873f21332`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `726a1d2757d427b94a70b4bcc43e576ada09f3a1f71402655dbc9991e181a19d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b9b5b1c92885225288dfbf2144f72a16bad02b49d875066d823d051e1ba37b4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8d7ac6834ec58da262eacdd328e5322fc284b8f9f0ed320482ff1900ffc69b8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `b4076e888ce3408b9d6e016eb365a5204474e0b234b66bca47c63051b4cfab6f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ee8452a1b3399a7052e2bbe80cd528bc9b5026e90bb594084e13bb05d478cf9f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `918cc03ad652611d8a68c5ef13fdbe3ba95f2226d98b73ecf7e23ab8825a471a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ce8bedf871f4baee0544d2c678bdb4b1b4941a0cde06ca0efac3dc9260fed462`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a161cb0fd195d880f8126525181715283558159380f6f037fcaf452bca88b01a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `15dcd6c4c9cc8f3d56a7e60ca6aa6925d745957a8926386865f93c007bdd6216`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bb190705323dee29240c32f8e833cb1ad806e10127bef43eab88d792acce7b40`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f517de3d0c06de9519b737de702f7fe9b66cd28a86624703017b8d5e63b87786`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `addf96334a02938dfe65ff25fdb73de200b81e501857b514148842b8ffdaa994`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `922cd177ad0f732359b8d1874a5a7d4f6e2e7a2e4a36a80fa564fb7012723ce5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `49a40beaf3d224dbcc69d6af311adfa4850ed76bf2dc1d05cbc63c547c8ae3a8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `62d37c7917f50ffdb8d6582f06f3d62bff56f36c4c62c684c58b6ab6b975fa73`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `695787f4e48cbeaa64d3c1a33ebf03cfd65453ce4b533dd273097d77d7335367`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9b4708332c142c738bdd64b514ffc43af40e0dc752e2588c723eb53ddc4d009a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69e10222e76275af5bbb48219001ab4bc5415a7dfbd9fae0e1d2e4c63d9cf29d`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `242c8cfcc0aaabf61e12e05fd717b9226ef15bcad6e573a26b119fdc243cc002`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d1524e5b8e9921fc763c325ca23c1bf0de7239273bad0f40acf7db7131b245a6`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `85d8a51a417669d1b0c971615dbf70ccae7839a2ee7e2c85feb5fc027c918b03`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `524b45c862aae05a7dd5256b463280f8eed3fbc2bac3aec40b9f6bb579074711`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5ec22e35c6aa7d6211bd2e60c2afda4b0f9c4f709b648d4c907834e4aaf8ac6c`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7510133de80cb3480734161f51ed4793909d667838c187512678d86678ac7856`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4c74703ed49e82683b71e22c1397651db5f3eeb82e6e9c478ece9dfa1a623c5d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ad4b426592833b7cbad3c4b2f30907150e7da8683d3ff6cd03b7dbd35e20edc4`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f6bf81c2ea90aa2a77b6b146b0cd9a5944ae7d433d99ed9c6c39a6141db1fde0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d754d917ac00d767fee6ead33c899f7f80900ba791e3c8bb3cc68dac4c1c52a9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6cc7ce13e4e711479887a40a6226544dd2df09aba172b2291d8a9f5150e455ed`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b4570a18bd72a537b666448d71828687599a311bb3ed999a34d93c7439804a7d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4b79637534a4d82ed31cfec1eb87feeb09ad267e5c829d860e64b5383d67fc1e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `711481fb612be189cbd39cd54fe3318ea520b2c05aff345cbbc7a80f95dc81f7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4901909902348efbc929fd50e70e3c960654180fca53e1c9d1788782bbbdb2bf`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d14790653148aec39c6e77c49a1cc14a3ece936ee8754560ed2646791f8e42c8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32e6db95a60d91134b4f84a0a61529e62b546189ff735746d58ad213564a454f`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `f6357088b28d1af728ff44377b72e8bafb3832b678538436914a6497e06b0575`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4726125b1a64fdcf82ea7b56f693a9e503abdf54e0b6478e9fcb479115f33702`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fb1459c5f80b9674be820e35b886a7d377836c96f0c48b4391a0d15e061477f9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `15eefa5e574fcd6697bee2c32167a164a6eec6b6becf78bef4369f3c734dfa45`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0b65b359bed04e0031ffabde9c66b23c199982ed84737633e053e7c260ca1913`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9d4581d978dc2032798352085eb31f4eb6c2ab4b768e8982c6eb4ce3a88e5311`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `350867a6d0afce3c57e57084266aad6d876f632e3e71fff94ca5e46a12dc9dca`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `bd397e54b24b358214b2530cee64616aeb496f6210f9343f6b21ab8759386157`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `27a79daeaa8b36260d29f80bb9d45e3365377322b2dbf866c3f773f3ff1394e0`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `f823a68a66e3078981087eb76cff399ea7c085d2f9be4495b7845b0471179bef`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `762e36e60783d8e5b379a19011c96485cdecc4b77d322214ea9ab2779e95bf45`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `f5342bc4cada128c56b9b471e3a8a45f4bf8e0a3f8c7ca33009704dfffd47f80`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model checks for an existing rank, writes the new rank, appends the label, then initializes its edge row. The kernel proof includes state retained before a nil-map panic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L61-L69)

Pinned Go and Lean agreed on 100 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Inserting b after a gives rank one. The mutant that uses the post-insertion count gives rank two and fails. A separate fixture checks rank and Nodes after a nil edges map panic. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Previous evidence digest `b65504d7dbadf61fd7af8d99225dcda2dee38e3a40c78831115fb82af60a80ed`.

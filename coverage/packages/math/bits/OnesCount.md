# Independent review of `math/bits.OnesCount`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes population. The Go comparison uses per-bit accumulation as the reference for the source lookup-table or parallel mask path.

Evidence SHA-256: `a420ef652a138b7c361df0d5684c03825b1c8c739b80e9cd686226185d085056`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Population.lean) · [Comparison](../../../../difftest/math/bits/onescount/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `451f03bc081a4b42324a42e9985011a5bd9275d8c58832e1fe9167577b8536b4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `0c1be490eb18db177c84f1f216b6ba6deea5172f81323b2fa3b19815965ba666`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `e9977c5bd117133672d077c7ae149a37124498bd51e0d64a74561abf661d4454`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `9f4cc0a39a0efb1fc4e4b157cc9c5fe1649bfa41d95bee4c5a595d81611dd5b5`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `5f72f93684c0d5f3df21b5ac13341e76f9e985d8a78958d70072a8c93618b795`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `c7458ca0aadec95e67e7c87388843448be88b043da0d986ba783c2fe92f140c0`.

## Independent review, 2026-11-28

The word-sized Go wrapper dispatches by UintSize. The native driver checks the 64-bit profile and calls the wrapper. Its selected Go branch delegates to OnesCount64, and the Lean model aliases its 64-bit population model. The theorem counts the set bit positions and the driver independently sums those bits. This review covers the registered 64-bit scope.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. In each of default lowering and source fallback, Go and Lean agreed with the oracle on 258 boundary inputs and 60,000 seeded inputs (20,000 each with seeds 17, 2718 and 65537). The independent control found zero failures in six cases for Go. Discarding the high half failed four cases, and counting nonzero bytes failed two.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `080eae471e205558fe22d90e8f4db1f85251a7206cc047d6fd443afb152ee345`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b92c2da52b1b63eda98e4f8028750d70ce81b888ea9d655aaaf491287f71eb2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0f37d3e6fbc349ce90ef8c1691b87eca109fd3c94a357132bf42a03b13651f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198d9cefafab3325980a3b90a209c326c05ae721d5344fffc7ceadbf4b3732f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6a913a4eb74196943b056124b615b76c538aedf3853027eb9af3ca2dce01133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3b7934c1eda224236a6ea8c9c1f0a765ac918a00e3e3dfec50e4e4eef157034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bbb2e25c23721075039f3bf8b6d83a92d1ba08441af193b87d17c52085b8195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5a8d913203e5da7fe524ee37685baa5f94a24f96f78ccad820ea3b6e41b1f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `482ee12b5b9c3eb30d9fcd2ac5134b6202dd3601a7b5aebd998407291a1ca8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `301be9d31df510c23ab42880b5dc165b3731e9ed2c40810c429db0506fec1b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `911fd98b0ac27575c7d7d88b0de6bc515b951d0c25900c19ee0a35f8651bb69a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a979094efa10fb2825833c893a9b8ce60d535fd8c53699d9fb1cad158e5627e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7bc3a6efbd25ca099bc3115fd3b6a1f49f071d6a884ec2d92d7f3da0156b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c992183cd6170bd0feb557f83505faf6a8c958e7146f5c33f1374ce8a05a7d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `902a5b4d7719305a1e5df15bbea13bda30b10bf8566a086409a212ea304daf79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0aaf9414201e93b78c064fe2c0d93045a559b42691659cd4dc9ef28a1b03d16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0337c8dff7a8435616a72b2cf9e1e152a9a4ef8a8772678e0c626afd0e5af6e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d90fbb548c0b3976579d35a1afbd80cca29fafc02304640a7fec12590fc7c9ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c409523c1132e69e68e9f8e6cda66f8c0bca9ee2e979dcc964b8e7fb87ef7e9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce95e62199486f5028dba6a90eb2cc20898bd9f5467866d32ed98a3aa12c2800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa98496e4546357523b2acad1b7746c601e5bcb671f6956be346a9be636e308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `984e7da44b438857d2a68d9d9a80d65ce1b3d0768543d9ae057a92aebbad330d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907db123cea2f616912c5e85e0006155ff9fa8a36d510cde1e9fb17122095bab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04aafa40195b6c79a253ebfbdd68baf5ca533037bd641f273b90fde00e7a3f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccaa54b791932bb5b7af27f1e2e0be2df58d3eadf8ea1320314b15890234931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c05c2b2fc9cd1c60c49887afb819cf049c79b5883426be714ef663568d5dc60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f193d8b773df6f9635e0f89f24da406901736838aa4c8e651bdee7e20d9fa2bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `592495a19f9b14804866a70621d5c97463e3508a81c03149573b86f6f1885f04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef68b50aad18e714e9aec32b9681562711c471a34f1c1e030dffda96fc113fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77b2f4469576fcb0b842ec4e9ea9644df476a8417fca82715194bc0a4d85da1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8fc4d52eb939b29bdb199898e3fa5c53bccfd3e09b5e383aabc184f91c82dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab6ab5930f84f2959fc148d8b1115482906333ce0f58ef8733065ee5e448672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67f4adc9fab9580becc63b1fc185269b7340dc422533b6c3a94efec44e44bb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9772ab20b527af3091955253fd18c19acce77db2eec49a9083aceb5bffee2302`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed84c7ebf837a28e44205dc57d1d93326bd3e9e07e89dd8c048dc3cdd00b6916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4e516f007835ad30b79de430854532c572d07d87f45a6baef9f0f773d007b19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7371e6d7cd9766ddf979a423626ec31afa3edb7593c895f7baa52a3eca5d9532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce4b30cf6ca4baeea2a7b866b6702651f5e8515074468ac71888bd23965a5a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0abbf1d40954ae5a9873c5957087157225f2c73d7e67f5ea9322b6d2e1f224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `833c7fb56747c4e56e9e0f2b7943387ae43c8e75c70a1d9ce846280923c57f48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40380659e20faff230ac053072c8fbf4833f9cecc9baf84442c964762464221f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48b0946dbd33835832bc898894b9b8af48a6a6a8983a5ede4e9bd692201ebaed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01736bb3e2bd32707ee3161d1202e8e27c796d6588e9525b16b03a5d16796c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf4e091432895b80242862b3a88aca01b788551a5d5d789881f5136599a1639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4013ebf7657c69b7c68a049e2f37e66a9aa2205727064430bb9e01f99a90702a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ce0e930a117c2dd3800e8ddb4f4a94cc796081c611ffc1b8d9802704f8e072`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4357537a738d2ed431d13b3feed02e7b74f5d3381b310e171e327e4516a7946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5287da04991c6084656eaef33369966110e3cc9fc74a74dce0fa494c3442c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763b5cbb3e66743f3e47ee707f447cc6ab240c4cf627b3e152aec282f9b58d69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6adf66456bc9a612939472c9d9ff479335287a989e66737caaeda34b5895a635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30d2481b80929b002944ae96bd064eb5d2c6ed3e2531e6bb928a119bfb6df924`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b76946e7411e4de07a2791e292ec675131c78a57078be30babf1eaaf04f5dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afefd9e45818e0be3160b72f116708abb6f051e449f873f787c876331dc4c88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2c0987dec0a14e95a964bff463cd8780e8ecae5be461e2f4d22a3256d139c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af172e58e0a39748a2e21a7b7356a2ffff2aee20abc78559ba8062b0f88402c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2462a8f9c797be176e4b8be833e8b98c9c1af38cf5448902347fc376f0ec1bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65fe4b71cc2e9998bf99fa564c2d6da00639a73a39f214f9acbf24388aa35cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0ae81e77d43bfa533406769114a2da2ba7cb14c7a6cc83906e24b4d6032d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05c1c045d509dcdad6d1f8eecd9926eae22f230d3dc596fd89c603a43bf845f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5945a529b20c7bc3b27269c8a96618f648a07e4c843eb16be0ce37143d31a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d96d4801754fce762d9b2b7f45f8822376018158e3b2bb55b18db95bcbc1837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db189625b640efb115f6a185a0f281c8adaee772c7600f51ce4973301abdf3c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2fb69453d3288de45367de8321fde20a7a39704ea56414479b6645138ee0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2336ca2fd07f0c0b9ff79f62722c6d02eb8633ff1ef972a77ae25608e574eec1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a078deca870fd05e7d8d3bb6b2b43f8d6e9e0419891ac81baaaa3c7cd14e652b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9998d4ba41cb4b60eb43d053488668d68f81327b363ee96ea62bb13fa440bd4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84da5c11406e5b3e1993cef8bf10f0df52f06a484bf67ee54978fc8e7ceebe5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7121553c7e773e1a36a01df19ecaffa0d217138e38009b785fb54b5ef57b0d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4112e8f2987c62b54c6729d530de9e27c616c3e4427bf0abd7ea1713cd02d0e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869a6733529cb21bd50b76c9387384948b18504109a0bb363a5969423a6b993c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41f13e890bf9ce076095379ac22e917a5dce3bdcc53f0a48ca5b948385c3325`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eea01ebc412cc0c632cc69796ad64c6dbb90973148696ee44f8776493fd30d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879a15baf3d2db8f45afcdfab443a181ea2b157b5594a0a7035af19329a029e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7358ba71338f423021e6586235e96258916047d70f77b5f63655b80f33426be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c486306ae4b305aef002272616fdcce947ed62f9f6b5e9e157cc88f819cf8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b60e5b977d61d9d10140e981128f2941250874567efaf276519470bbe4a0b4f3`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `076f05eddceae2fe5d40db5df85d55d5a975a0bdecee0b05e71fd06b8155c8ab`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `894de93a99984b342fef01f1c2608dbeb1a57c07cef2344f2817014a2c060632`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c2f6b954f6fe612b3c7629b9e25fd69408760054c127d941c5ca1d9d3716e1df`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `26d8a3a6b274593706655d766a660bcd7fcc2409239169ee2657537853e293cb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5f32fbd61a9e60d16cdece5189a22919acef4b88dacb1d7a328ef2db1a7c5f6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f3272719c8295fb45e4623bc0008adb9ab3f46359fab27608ef52577aa9cc29`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d5245bf50849c443a284baf05246776a388a32c5ab666cfffca60692267ebb5a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `880c9a2239c11df338038d6a6270eb40012de15e128444c878ca1883349b29b5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `53d9cbadd4bcc420a0e7a3e463949cfb4744a3c87ce69d5938608947835be96c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `89a44e0e59ecf3ff732adbb44290639db31702372dd29f8aa6b6007fe4ab45b6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `3f95a428b64dcea3d9ccc835fc8bbca3273b08d080e75e0e29945eb5f9f9f4a5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6275e69f487a3472ddc1dd92e3e49ab4b2ad62e74f0a0662e1daee6a08a1b099`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `615600e31a7603491748327f4e78d9ce395318221befa2daa45cd6bb941211d6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `252e4ce0116d60cec71f5afc319ba4cd0fab496e38b03a7e3e2a0944ba28d099`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b00b1ac230fbd30598d5cae0633420256bb0c73f3c422f33fd9b2639472a611`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `282e0932268adcc79fb49178aa1cb757b3a03916f770df0f90c005283593057a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8fe7f234b106cd95f3fb0e7f6dd80fe30ae6657a2ce3be648bfa0603e98915b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c18a5d4e003c74f9d6552a4f461de71281d2d89cf048effe925183f8c26fa5f4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ed3709f59a7ee0667f9a92a4cbe3e8efac75ed7e294a95f628b12cd194aca44`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bcc921543d4f47e23b8b50065fb87025d613cdadff273bed39361772b060ddb5`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a28804e36290e7624503db26a659003b97d710605e8e40506d9871aa4ac1b298`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `461731893bcac702df8a3947908601b6c7012490f6595598bd7081f9b637e269`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bf36cc645468857e2a26227e159c7281a5b4d14409aa1268fbfd5c5913e97280`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af7c99d2245e4fc3a5dd13c472e1f346ae5520e26218a1e5472797e100480ff2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `afca03bb006e69942013990bfb66e2042617effe4619fb1900752603c91d406d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bdf8325d227df333127341ccdf6ca4031c17429dee0634059836c2ac9951f157`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d4a52c4395c1bb8783d7c771d55a1fe972de0bae4da2755498c94873a9e2e687`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d3dd515db61e34bffe5cec26bb119a6df199f997d6edf7c13af9904d88c616b4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a8f0be503c46a0ed45be11abc721be7095be6babbd6f75a31f36a75c0069bfb6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `153d68e7015f3132f40838fe6327fda89d997860d6e384753fa4d13b372aa2a4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7fe6ff06df9729f7782b66439de9888da66b5acf458a909ad49b61f113255544`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a712d8f8e6a793148425f4a6f8385a533d5d7381b181a0bf8ba5d2d2f91acc4e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f03535d0d95b871dca42fc022a39cf6c2c738ad13f8d9cd318880ab6dc18182d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `9b292cb21ccb261eaad0e3629ffbf511f6455525b1ecbe467f4771a98ce05a1b`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e5475ad0bb5db3b0b125a9709e80392ea9107a7e77ae01a2dedf1d6525621bb5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `ac4b9b0b211e905403ebf4780935884b129a553100d2ef7e447d7455a6953eb3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32aed13a6e898d525c651af34fe8d9784c903a900a59dca206e8a372dd3a5d30`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `fac0f42995c8d290bebd901a78798568827e4b866b4216a34d8c4cf937b49bb9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cbe3961821d79a948cebe5a17bbb061562e2120651c202c7877753fc719eb90d`.

On the 64-bit native profile, the pinned wrapper calls OnesCount64. The Lean wrapper uses the 64-bit model and proves the result for every 64-bit word. The 32-bit wrapper is outside scope. The kernel theorem counts the set bit positions. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/math/bits/bits.go#L116-L165) · [Lean model](../../../../lean/GoLean/Math/Bits/Population.lean)

Go 1.27.0 and Lean agreed on 258 boundary cases and 60,000 samples in both the normal and intrinsics-disabled profiles on darwin/arm64. The sampled comparisons use seeds 17, 2718, and 65537. The second profile disables intrinsics in the driver and math/bits. [Go comparison](../../../../difftest/math/bits/onescount/check.go)

The shared independent control passed all six fixtures for this entry point in both profiles. Counting only the low half failed four fixtures, and counting nonzero bytes instead of set bits failed two. Run `go run coverage/packages/math/bits/controls/Population/main.go`. [Reviewer control](controls/Population/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

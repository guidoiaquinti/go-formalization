# Independent review of `math/bits.LeadingZeros16`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=math/bits` passed 49 differential comparisons with normal lowering and with intrinsics disabled, plus all 17 registered reviewer controls, on Go 1.27.0, darwin/arm64. The theorem characterizes the high-end zero run, including the full width at zero. The native fixtures distinguish the result from measuring the opposite end. An extra Go-only bit-position reference agreed for all 65,536 inputs.

Evidence SHA-256: `d4783cd839675cd55b232c329f92a2c03b13f28ebf0bb4c7ea713c8b82096d5a`

## Pinned replay

The full `math/bits` verification on Go 1.27.0 darwin/arm64 passed this declaration's comparison with normal compilation and with intrinsics disabled, along with its registered reviewer control. The verdict applies to the recorded claim and execution configurations.

[Model](../../../../lean/GoLean/Math/Bits/Length.lean) · [Comparison](../../../../difftest/math/bits/leadingzeros16/check.go)

I checked the pinned source and the registered theorem for the scoped result. All 49 registered comparisons, including configured source fallback runs, and all 17 reviewer controls passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `0ec2baad2fcb9825a79b5a742af07cd8b6aa71ec756a9d60af741b631cfa2ba5`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a2f6c789e8c4e834b9951a4ef451c9944b7902597d648db341df4f7f60b59ccd`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `60752383dece5f96d23c96e8cc71eab0e0d00d852bf9401750d43d1243e04ad7`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `a96359fb6454a3c0add312bedcadcdead7124b4e80eb6abaa85eb82c4ff3a895`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 49 differential checks and 17 controls with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `8cba05703d1f0f34430606fe6d9cc677f4c0ff18acfb479c0d3b832a5c1c9819`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 49 differentials, including registered source fallbacks, and 17 reviewer controls.

The preceding evidence digest was `3cd8da44a2c845200fffa264af24912444ddbc3a012098f48efe402d9525bcfb`.

## Independent review, 2026-11-28

Go subtracts Len16 from sixteen and Lean follows the same subtraction over its length model, which proves the remaining width fits. The theorem constrains the output to the input width and gives the minimum width after removing the leading zeros. The driver computes the same unique count by scanning a descending mask, including returning sixteen for zero. Go passed the zero and all sixteen single-bit control cases. The low-end scan mutant failed all sixteen single-bit cases.

`make diff TARGET=math/bits` passed with Go 1.27.0 on darwin/arm64. Both default lowering and source fallback agreed with the oracle for all 65,536 inputs.

I checked the shared fingerprint changes against the isolated review worktree. They add the archive/zip DataOffset and index/suffixarray readSlice evidence and extend net/url alias evidence. The math/bits models, drivers, controls and coverage scripts are unchanged. I replayed all 49 math/bits differentials and 17 controls with the combined verification inputs.

The preceding evidence digest was `240bdaa3c4dbe90930b4a7db8b516e0a850403f5829938007a5617ad977c6099`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d482ad4a1d9cbff88f5c58b3ab0338f67de9f81e001b8692bb99ba3f9c41b850`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb079f3b8bf34c9bf506e6d223106cbfeb9a6acd5e41cbaa757abfc2c960d15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb73c248edc4e2e38a17cb73857f56ac26768bd7e01a7116ddca3d5ae67c6b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b33b1351fea05b94082ed402621607358a89ef953b7e1d9eefe51b8514c1a7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee7d3b79d98143a110a227015487eef9453fa6946faf963f8c99594126625973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24882a11dd26cda30eae627a021a7935f1ca7c210c2bba7cbee80dbb33b0979f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed54fc299e0764748609119093d701171b4a005e9d4edf470b188b1429419a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6150f93040c24850770b0b4e567e322e940f658d4acd397716d66f162811a89a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab3c07250a9167f974eb676e83921b26b58599a9eed1e17acdd0bfc5f582010d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d040ff45c41522be3b0d1e7012bd2a63bf8b18a9697801ee75233b2236fc143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36234b9b3fd65b944c3d60c1a88fdbb3531a8799aeca68f4609805cc0be7122a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74e9dd6ea7707b5f92a7d18279cadf414d44888d88e6997109a58f2bc0faea4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b818777ba1ab2848dcdf4223d06ce062e463c6265b024b01ad6c1cd3502249f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef18df21bcbee0350c1f1627e680c9c102f173fdd4fb1ca5c2f5121ca02f4c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f5b7af28c216ce86f5918bc51fe31ffee080c6883db09b0e21afd44acc27d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ecf452abf355f674bac078866fc11c53a3a7a19550a61eb55dd52d8ed1e3b57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfa76a27f25009d04905a53c4746b9f0f4cfda37d544f4bcc22be935904564fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f78233c83fa39969827a5ce5d6da1fc017a4e04ac1f2ee4eab312a1a0aaf3f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be834596fdceac90613a15ada3d2340128b95fd827ee69df64e1ebc16bd432c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0528c22deea81904112c894f7cf7a8b40bab469e2d7ad2a9bde340d9519c5919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acb2b1c2c6cc0ce18272ac57f9c9f7fa885b93aba8d5e21c3c7951cac3a05a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51ef04382a5f1e57a7115ae6c9f52067ca69961a27a5c5ca50f4ddb072b5e634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7fe19f0914a298ac3c8f23faf45efa353afc22acd4edb4fb7265e68839467e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3499d40ca70781de3fcdac53649fc5c9e135e633be68aa2a51d9fe033710dc6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245f4aa1dc9a44a3962ad9cb4b6956b662f0cb3fb0230c471da88eb11643aabc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2b59c38cf64a631ad92020f65dfa8b8f42ed0c561c8ff912393f61484e318c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ad9865e835feb73f67df13153ebdea34d0fee7f562487af6d80b2eaa919989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b63419953de38ccfc4ab7b226867d54e95e87154d0000c3db75d1616e7646ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0909320e6245ef72b8d85fab8c417e6eb73295aceb561536bdfc5c21ecd8ffe7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab6a8107afa0661b6216c1205b21a075b442b2ea3d9bb6e297df303ddf7d623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eaa5eddb5b0beac4931060a0c7ea8f56351c05a66999a08f2936771e752c466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `147e61e138b5a4d72921c7d582ed807b01c08d23f4122b17bb45a2303e7f2468`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6df48037d846b9169564119e7518612bd498e008a6f06de4362159679ce3f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ad21a9af042599c60c36e778be63d8f489ea41d14fd3cc7aab1b4c4c5aefdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603cf1354f95d0f4b785776fcdc623af5ad32da56c2fc7aacdca335d9b5ea210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0d71085553fd2730d69003d0397ca37e7c37639d4718e6a4c9856e53ec1e12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94dcc005e289fd039142f4e24927da71126cc4c2b8e2645605b184c90103196b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb46846144b46b8776938ad09ec9cda6793baf88cf80efc67ec185ef423074a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d2d515f202c73fa8f6282613760b37b291183c06320cdea871db70b21934e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5a99d1f52b88673f74bf88f4b6a78923f07399efc4365b12482bdd2ea66a23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591e27b97343a9af514d7081d0a322c0e6a5e005f97d3450bd001f5fa0cd7208`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c19ea4d93c3d8b5de2326eaf40a01209cd755e4578317acd07d1d91d5ca34cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb373ba49d38c0efb9f9f47f51b44eea2af6ed0cdd4e51fda209e98d4bc0a9cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a4c6f652b05e800ec09caa7766355490db15483f20b118f35ff1c02c42d49c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4813618e04b09ca6570be4ab5f837c5deda0bbd39b55e0b7711e18abe0c667f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f344b3bb0d30b9c7ccb60ef42aa32a8ade961ca22aa138c7f0592ef614bcfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d3e2eb0e62d52dd903525f01de18855df8415a155a80f774f82cef5e6c27af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `075d6dda99306e1d3968faf2842fef965d51b826e4c7b46902d8459582d8e1a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b651416efac9b9bc920d9d47afc56cf77c51b7e98211c6f7c24e06eb1a281272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b301d0a534881fbb91b7ae2e2784f620b43cd1e9c6f2029ab0c17bd81d71cd3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60156bf212927a75439c383f4a9f5fd8ad6b2c378b54ed7053a613f428dfc9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d807475ad50574b53eef6d261bed7a6fae374337a102db4e9f35849701bd0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1374c4bcd46e0e94e17e3a6aa501a3724baf660bb7820495713d4b343fe4cc93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0f3f4045bff65ddae6dee0b4543d82943e278c5a29dfc9be8019241b57615d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be8d94248c4835ccadc4183d066d4429421e680ce6a950f566fe4cceb6c7a3af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f90cfd12fb3c2a8c16a94a05a6bb91c3f7506f63b41697b424ed05da792c0a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d2e837485b23706513fc204f9ee0d00c301349b8895344bcc9b70bb6adacebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03618dc2d08d6da2c973e28b3e2fdeb246df28001c851bfc85ca76804d9d9e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d75213fba7a5e189502d68addcf6f0a2172280c97e30432e5dc55637083a09d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75592f84a6a3810df7a0ba31654228c0e14047423e50ce5826462177b43a85fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a3dd8f115b29db008a6a13881c8a703ceb6d96b9d14e945692d990730f77f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cc91ced90402a4e0a5eb0abe4815ba98ac4d04ca0c3d682526132bdf113933f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7e1abdae207d8979a4a041c6c19baee5cc612da02408cbabb494ad8b4b74af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82647341c8edcd28215756921166237eefa0485e5d3f34a915cd5f5fffc1457`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f50d1ad43e69828e6113189a669662d1e965d3ffcaa733cc76a43438455b92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6df768a78547062d52a024b9d06543e1335a26c78a28d246ca77f7983e0edeca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5dca9a172394e8558b7aae5c51a951166629b4957ee266e32255c390cb4b0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75452976d7cef384c7e0daaa3ea5dfffd51919ba732c2ede026a52b83be57373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76c31f86912fdfa0a5c18110193b74536e5774aa851ceb2b3756acc99f191da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d345fb84e63c91f8189c26b903fd3aa0e79c2b6fcd02df5715536a8cc1ef57a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57ae3444ba71653a74f86b947138a22e693ac466ef9db0335444c08e0b00f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e849db41ca6bb1ab6e0b6072747d4b24939c407f9c11693e73ae45858a39adf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bebdc5722bb52a8b1e3024676a3d7ff9c7cea78d882d67cbfb189a76419c5762`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25f5ddc16bc13201f242972e9833eb921d45958e63892640be29e173a4afe16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46476c118d25cc361ccce442e4d71e09c7de5ddd996cfe0ea092a33220a2fa27`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8b87eba9b59fb58240496c179fdec8f4caa02562cfde13dae9b2a837b27870bd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `415ef3ac22bc27687e111f8490cd0cfb8c2b1e0a61db7d38df2a0de43332cb9d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a859ab917b0e4a9a6adc0b60e221fe20c533e5e822f780bed26e7ec3d8d8fe6c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `80b143f2c156c9c9bdf6a869f1d06ae57a5d4432e8c77520726d9becc156fb8a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c5659727fbe4cec1fcebc0dd282f80d6222cfcc3f74dbde3ea90982dd0ec24fe`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9edde5e8d9ea2e3bbe7f6f8d59953a2f7c2d34d40b4fcd7daef30ea5d8c89038`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0608c8f06bd4e872e6d4ce4127ae995700ab7d730fffc4d0a7d2312154cb2258`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5b5d53f36d3563d9a04da2e57839eb2f531e013deb1cf8d1dc502d8e3fccbd8e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `638183c07c011c53f5e5a9b91ad5e4567b36ffcc110aecd9f75e8c1b9839d45d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `acb19e3dec88581cda30cb9f8e98c6045bdaa7b5770bcfa458eeb671f3200c0b`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `5cce1d61a1ca59643ea3d58244aa0e7ef097c2b4ff1120a23acead149b6b1119`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `268f639306fb696c0f4c3b739a1eade19d713fcb3e20cb2010520118b3ddd791`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `37176b240c909e4a8df09af0cd9e27a42010e3e602364a806a3c06ffd3ed4e3a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9f3f9031c68d6ae293fc338477a16f30acabba5f5da8670ea1bbc4ed65fea62e`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d96bc6c6f7ae88e1be5c94275b843298a8fb8455d3f4f6ca6b64a837b2539acd`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d327de9990d1b09ba92e91c8766a711fc8304ccf016a5908609e2a8a4826a7bb`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a2fea0249807f2a306486f39959055e5868abcdfe01c5c367970a88fe999a6a7`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1cebe9f865a4764b47959cac540e6ab61fc5e2baecc966ce851c459ef70fb5e6`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `650f6b4bc52317593172d2db78575c3c3431df833868de9a79011cc2ca9f5195`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e30d84cfc76d1e346a96a97f69b2c93dc22bdd0fba290c7414ad8abfecc90910`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1d7e910959f1ad096517a8b590e9ecc270efb67138e47b175f2140b44fb4453c`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1a5fdaafa16247300a130f0a9700aeb31a988f234e6d776898431a92745f9861`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67e45129abc9a822f86f73cd4777f30fbc45495ad2d835c955a3b66423340194`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e92e4153e70ead543b2ffbb78ef76520cecffa4cc346ba75c5c63ef87d5098ff`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c00db66a2e168a154e7e3d4a6d6a6666e24317a3ec63811c67685c376a5a86a`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `19bbc80cd365546c833862e69ae3048de715d71aa83b920f876fe13357698aec`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `69587e4df4f60d17e800dc67f1a9ad6777d270954736af38134646578e700268`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `af6916f9c0d9c599d268efc6c04d5efd31d8ea9bfe1d40751d394b22bbbd877d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e947dddd8b0d04d51fdbfc83d309fd7d3e251bec346b00111712e389cec552c2`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7a2f89900ace60789997c217ae3caa70a253fd2664bdee7ef06eba60d10e7f6d`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `8d723bd92bc81f9f43a1982f8350ccbc3c958bdbef5927cc15070aba9e43d5e4`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a86b57a426f22b3a09cb81eb2781f69ea8cbb505bd2c5417e7141869a6e31f62`.

I independently checked pinned source correspondence and replayed the normalized `math/bits` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d2d8d7c82b9ca5ce4ccd8bf072db629a6a3344eb9902103954b235b22b5f492d`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5e12bf4b7c6ef0eea407e3c26894ab87883e872123acdff713cd3941e906e52e`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3fa39a5ce274ce9fbd0f5a49c295b48f61ae88c100ae2fb3a25011556444060a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8d85aaf6b2928e9b1b2d58549863f7b8d7ccc039d470690ded0f9779aa14903a`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a7739c1a15b54e409baf8535f6b5c31f54aae3880fa35345a2089f5e87233057`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `math/bits` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `8542f72bed28ad201f77fab3307857585ede919bf4c08fa1e6775c7d0fac2b70`.

I checked Go 1.27.0's width-minus-length implementation in `src/math/bits/bits.go`. The fallback uses an eight-bit threshold and shift before the generated length table. The Lean model mirrors the table generator and factors the wider threshold steps into recursive half-word selection. Its theorem makes the remaining width the minimum number of bits needed to represent the unsigned input. Zero needs no bits and therefore returns 16 leading zeros.

I ran `go run difftest/math/bits/leadingzeros16/check.go` on Go 1.27.0, darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math/bits=-d=ssa/intrinsics/off`. Both profiles matched the top-down bit scan on all 65,536 inputs. Go's compiler supplies arm64 Len intrinsics under default compilation. Disabling them exercises the source length implementation.

I ran the shared `go run coverage/packages/math/bits/controls/LeadingZeros/main.go` control with both profiles. Zero and all 16 words with exactly one bit set passed for this entry point. Counting from the low end instead disagrees on all 16 one-bit words.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

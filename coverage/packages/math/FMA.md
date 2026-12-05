# Independent review of `math.FMA`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/FMA.lean) · [Comparison](../../../difftest/math/fma/check.go)

Evidence SHA-256: `023ff1278250f048c8fa1def2a23cd086dba85c9ecc9149fa58099176c811915`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `82d0b3728732f1c13504c674c0511dcc2cc3f3801d16a75a5c28aea7b1b5ceca`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8929eb1b98e972552df2df373dc5b50967d258e27e34f3842dc188495f724784`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c7b046894ed10555f695e6189b629bc7d549e3eaa0f9b7464aed16cd4eda6d4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `05b3b41221f010d0d26b6fe5a306612656f6689aadecc819fe58a34d121dca4b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `07c37373dc2f5dbcaed75a40552b11012b2867b106f9f41c910ef54e458f0b3b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3b3167ae59a884f37f9ef620c17a048234d40178388dd01e5515c8ffd929d556`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `26eec83319efc2638721558c90fa78be737cd12a2db0ac815b111502fa58bc41`.

I independently replayed 27,005 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree. Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed within the recorded scope. The compiler-intrinsics-disabled comparison also passed. The registered control passed its distinguishing fixtures. Previous digest `efc8999034d26ec23fe12bb6c8da9febb50b7ff02eb666e7e5167533b0503536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec2bedc957547b433e26bf1bef990fd874df7b0aa579538cb4b8d97adfcadc70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599d04558ccec2cdeabb7275e3902258dd14a9578ae56a88a07cc1a676148b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1005afd38f07e773e7ea68031e4170f730d4ad18a745590e4a64be90f9b7ab9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efaee0f0a74e67f938b2eddfa8fc3ecabfabff257457366a4a32cb4c28b78adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `891ade5f44fcde05b07d2c50b27644a8effb2df3e5ecb31822c58ad2493569b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd4b066bcd4ac04ac4005ab5817576174eaf02e5a27c2cf4fba41a921ce15b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db55ea962939ffb988f64389765727442dc59ed602c418af728af431bb97f44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09bb09167d1826eada568ac82a3e4cf22e18f54a14a85351faa650a7acf19ad1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18fb32d942a9d50466b73d9192b21de027646bdc9534565791ecaebac1166b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72156c87dcc7e7ff0bfe4299fd422efe7433623ff2ac8903f69832b6d2ef7f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddb2b3b89cfbec9750e4c6fd8e8cc89067233645372d5254b5a1b61a2555c434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9226886c72c71ed80a4b025c0f661ed5833ea677cb4197aa4031c83b3bb963d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bd91ba1186ca9e5ab701690e248b46eb4d448d6e5e431fe7dbe5a9f7b7c57e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093ac0675d7f6f3e9c4c771e340c76bb60dd2a94c62fceafc1489f9f5c40989e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcfe222fde4d1d0714284f304eeb860b352b3bbc9585c98cef089aa95ea8026f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5bd3f49e2eedfe6a0af35e0c0de0cce31531e57aa0dfc80eb4f9f6b2dfa4c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `965c8b644a05eb4fa0252d8f0d9ce2236d005721770de4e1e2bbdbeeda1b16be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d33c69c4744514b6d2250cf80fa1fdf3cd9fd2af68ceab8e1546615a7cd999`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c4196902a837e5ce816c72ae3af104e52001d14d75a6149fbaffd96302dd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a12a1c492d6bf643182780fadf93dd72537276c996a699a4e376733fb3d6ec4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d184978c931bc7100dc056bfa7453d5f46b3de0e9019755a4e689c820660490`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `484a9d3983bb5714240ffd794dfda9f9c3b855537e639152b5f7ea418192e872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f083b87b740499e5d463661b7e40e20f6c6f44fac83de47009bd8354d7c0d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e08931f8087a1a109105e31b4f76da1a558aee65dc2d8f26a76e0b65c4f7a612`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d11ed4886ecae0cc8448216ec5c769dcab4a2817946008ec0ab32cb287c62819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6510e9d0225679ef8db4a27d917390ea6912db0d6126261b8d2f86390edbe0b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9998faef8f2ba4f3a09cb22fde3ffc103f5bcc6742e39370836a0d85919dee48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cc9a458c8cf08a2209bbfcf2033e4cd848ef1141a4ad436edf2e94b0fcf9cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f298dd1406f1be837d63496353cda92a988d17057fe8e49388ba05dbcdcee1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6238545d7310137ab01e92113c3b85f9dd1d0a25ec53540efac6f1d919757b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f48eb0614367744d877aff3ab11ff181a7fbc31befc10a0ec90fc9a204de5e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410b9e38588e459a090b134ac94f278af3e54d349ceffb3304ea5c9a2b1e9295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90438af003ace382eecd70699eb4be2930bffb82d7b6c80cb55c9cc035cbbf8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910d0c411939d4da7b3a91813ce49968b9930cb241c90307a9a1ed290761b60e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55920830ab8306e05379169960ba2c2ab2af98d2a87276a40edd4849652423fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca9ce7dd0fefaf5e1283e491d677c34161473f2df0102174efdd64404876dd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af8b8da7b4da9030a07eb3888fab192ee6d905490e444e5546137d2a27dec6ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b85f2cba9b194a9cb07fce15e977bed32634033522de2da65c5f54e0a702c74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b757769032800595b93c27c486a5335ccc50da4c91d734741180b030fa00a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b6c7cdf17b008da33cadc37d6f15e24a54cc927bb5e5af2cf2df81c7e19566`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `746e3ed3bc605db817c3355b3014fa1d86377fe7ede7ffe20f3eca6a0c188dd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0696ebf450016f466ea086fd200d88b85cf773ecd8520967b57fbc05e97f7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd4e640dc9970a36e2def4793ce0a0a7661aea9a67788d05b976210a4d668d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73f5c68f0fd47566b081e83a96bd7031c9f898fe4f3a80c4d1c4c462c8981837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889d095f949fa554c4c1ecd9332b25038813949acb42d443a2f580a9429b30f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7f8bd0c6913326c3019051d49ba2ee3e048f0fd90dba6afa5eea5f1b95b7f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8f88427a0cafffa153cdcdcf6266d1d29f60aa2b127837531f6c188fd9fb685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb9b29f3fa8d3f8080f867cf9def6e6b2bf15b0fe78ba98c042c26341e01eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb539f22abce0d37ddbef35a1a90f8bfffa0d0d47d09cc3840fac8f479f5473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9f9a5f46f8f1209cfa93f631dfdfcc31adcdb8266c9b96090e0fb2f378030b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5589d759e859d26dc610083b32c4cdbce7ef31c19167b8556561a16572d3a29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c130babc606fa602e338ab5a123d3fc773865a6c187ecc3930b0affeaa4062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662e3a75f0936113d908b52bf3db4e113e3e1d62f5c4a42e025f7e13d1cc5406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `989b84af13cf3328d7d17e0168866f156c8ebf7f9a666dbf15ab5eb3cf23be25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35fa357fd942de84eb81dd21e1ebbe92e65c973fd2db507f8947d01780dacb8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45d01654873a86bb3da24e030ee002bae5a313ab2dca2db8e5754917e5ca0fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e0d6da8d8ade924e0a10030ae1bdca610127e6759d782078f2575b2fd3def6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fa4deaebe3d6adc9bb7895a24e0516111c45ea88045dcbdab131f9e9e2c61bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975b7ee8f0dce3fcfcc61ca29d4c7b6b80c1c143ed52c9bfd59c79faab811ab2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be8410c408ceac2447ca6d2152532af5175839ab3bf0470f6ba99cb2acf39cf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa29cb13e5fe2f8964f7a200775e592b05b56ff73142b5b094cbfabc48fede3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b13fdf5a09f4babad88d2cbc4814759f2801321f2f45ba99f312a4e8e4fb1de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f9a8dc6706ffe0b5d5439a905139e2ebacb29fb55d69feb36613f77a4a3178`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a88e660aea1a3bc42135a38f197ffc140b53fd8168a18fbe2ba4a7d354ad1e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c881a6cea917cc3afd444c7bb5fd359899a91c2e8245e4c0bc7433297ea9ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1b41740b8c55e0fcd366730af10e0be7709ad23bd5a5008a5b442b5b1e1a344`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2c0379c87af70aecf42c6d4f123b407c8abf6b7a6f295f88d35e7904f4b76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc27e747220cd52c9c15a2ca8b894cff040deab8c5d5fa16d67ba7f9e9d61cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `928b13d0d02e739cffb718723a99a2730fbdb559e1f8c3a8e034f63bedf2d971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b67378841cba44dc8f3cf2f4c8adf6097f998b456b800b3b78d29cf6ab0511e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bb983b5b1dd93526d25be73aa4ee6594a8c7b966c76a7f27b62941a7066a095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d19ed7e94b45f2fc5d52134951c8c3e5f4780a914f540783ea059c4a6022ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b7e5ab1489f57f634b96f784723a2e588ac6310b2e56942ae4640edd6bf15c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e358104dd3f11652f9cc50104c744fd442d057d2baedd8a7590e4a31a61ff665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fda3af922a19069c4a13277ae867460155d6d8e7c333433f16b40f367939106c`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2b16487c4ce38bd45ed4d4aca8f77113851109221d76e0dd8048957192d1ec02`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e3dd0a4f40bbc789b700bbdec26f102d13e3927df1e4a8d07e51deb0529b27eb`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9f087bacb8c510d8d9434247a1f8bc83f33077f90449910456bc444234d5cb6`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c91220ee824bc7f5ff0ba9b95f6d2e22956e948dd64a037935185e982491d824`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `46290b43ebf070234a66a8c77678e0280becc9e5542329085dc9eb3454b5c2e9`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `eb7dc14fad3cba72a2e8da956a7f86544e198a074b300d67112304d12e30d65a`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `14b873383e38996249072ee92b5a285227bc9a6cff1c86e0e08eb04302b2da75`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9ea5f50c52af543d55c320d84c93ad7a3674a7831f47bf92d38ff5274d9156a1`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `cea4bbedb1b9ad249959b6d2de4b8ece907f522e4162081e4cf1ad82e4b5f394`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d27da254305afc443323fe08d07d588ef5b2073a439cef3a0615664718f900b5`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `7c8933a59c0a2d467d12398ea5665e8b4a795c5ab1b521800af7569b6e813b23`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `148442ab45c481490ad269a3859d1fe0542d8964ac919b6759a9ab138fdb112d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `659abc41cbcf81cdc844b2fd695083099ff3ea66c0fd212770f4e96271574e29`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4d9a327173789abd51e1803c34494b6d37d2e6f1c31b2fa0e5bf8d593598ddaa`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `df8a5a05821b98a6687fd4b567bca652fb9f30b9bd54ea92f5d1f14c9ce85efe`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `adff90bc9db18f2a7b9f78907af135dfd71de2222a42e72314afe8f93daf3676`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `a5b20a73b6bba8b289c269bf141c09a20d7b58ebac226bd75e60abb6e219a9b0`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c8841453fc3bbf42fb57d0069bf3e22bc3505689ab6b53325e43e2671fc8727d`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d99c2f806530f9b97263b87d7bfdacac548567c8bfc0ae3821527d236e4e9eb2`.

I independently checked pinned source correspondence and replayed the normalized `math` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f4008899e95dd6d06f25cedfb63ab240ab67e19ceb31ae29bbc2d17264932092`.

I checked Go 1.27.0 src/math/fma.go. The implementation handles exceptional operands and signed zero before splitting finite significands. Their product is shifted into a joined double-word value and normalized. The source compares the high limbs to order equally scaled terms because the addend's low limb is zero. It then aligns with a sticky shift, adds or subtracts, renormalizes, handles subnormal rounding and applies ties to even. The Lean model preserves those decisions. Its kernel theorems cover NaN classification, the signed product path for a zero addend, and positive zero for matched opposite terms. The full finite pipeline is exercised by differential comparison. NaN payloads and hardware flags are outside scope.

I ran `go run difftest/math/fma/check.go` with Go 1.27.0 on darwin/arm64, and repeated it with `-gcflags=command-line-arguments=-d=ssa/intrinsics/off -gcflags=math=-d=ssa/intrinsics/off` to exercise the source body. In each run, Go and Lean agreed with an exact rational single-rounding oracle on 27,005 boundary triples and 60,000 sampled triples using seeds 17, 2718 and 65537.

I ran `go run difftest/math/fma/review/main.go` under both compilation settings. All 13 fixtures matched, including exact cancellation, halfway cases, a sticky bit above halfway, signed subnormal underflow and invalid infinite products. Separately rounding the multiply and add failed three fixtures. For example, multiplying 1 + 2^-27 by 1 - 2^-27 and subtracting one gives -2^-54 with FMA but zero with separate rounding.

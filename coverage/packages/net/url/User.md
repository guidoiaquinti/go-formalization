# Independent review of `net/url.User`

**Verdict: FAITHFUL**

Evidence SHA-256: `90c01e3655fe5ae4cf1026a7db69d929da7239b79ff5b2ddfa176eb60b4aff4e`

The pinned constructor stores the supplied username and leaves password state unset. Lean proves the constructor fields for arbitrary bytes. The native fixture observes the concrete result.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. A supplemental Go check rejected escaping a raw at sign during construction.

Previous fingerprint `81c23f08c2a6efb71a03d52a3c1e5be5b13cb1c8bdd522c1025565b176a50934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56837291d3bf327ce8b06ed7d270a69027f4ba3a7a6c073d6189395cb330edd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea192700217ddb931764a28163f8e1d40f0fa5d97646192b61b3f6866508a7f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac8d3b3c68d50263e7b73e91dfa7643cc5f59f9bfb61ab87ac289134f7c7f41f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ee759cbb212f0854678cfceeb1db40ee2a9217bf5021b340f05a962fb8365bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7f69c129a79789103c86e5d9e19691cf7afbcc9fadac17f864271685db210af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a32147d688e7bb3b40e2965806d936b784519b0608655762bf3c25f18b020a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dc79fbf782226159f569a6a1f50b17965a1b440ba71c7c47e9b85dca9fb6f2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddc8c73c40aac2b81de6aa6a482720e2eeec50ca3d064778204b77686644f1cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ffa5f15f5077d2563d1decb32e01267ccbf56b9c5e51e3eed199c1f4c8a3721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34537c12eeedc8fef6858c5a5e7743919273275e156fff4add24cb02953efbf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d861afcb7b6ebbd00c32c384cba061c502d4daff6732576107c6a3c984aa44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c23a330f289032d95e5570de1fe41d16dce8784e6cc36dd7ac89a036c4c3195`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0702091145da8bb5b47a082df1bcabbebcd15ffb76ee32115d4c4b4d6e060b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7ae4f3e2e525796e495f50bbee6f4cdb151cac3fd215222064f29044ecd8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a812c148fcd64b1eb36fa7eb83e6188cdce41454d8229d040566bfa4514224b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7caf0f3e6ad7ef4baf3b1c781cc0a7b2f1006a634eae3e50db12e39b226786e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c6b6860843c82868c276d153015605256ab8f634da25e20b9fe899dba8512d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dcbfe7586d96541676d38d2350e5669370d93d99972b4e65557a1d05ae89794`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c6af8fc3ae0cdf336efd7bd23ffaff1bbbd618bfa3a7675d66a38df8d33993c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae3b1369856d8d7accf560bd41d98c638bcbd7a7dc7641c8a508f9d8501c0c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6aed0a040ccef92e99ddca309a0e8410f4fba19754150c57f81c70b3b941b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0bc250110a74a05db270f27dbe4fc0facba70020be49891a28ddd62c71e3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e133e3b82869ce4d247944e75ac22029e53304b40d118289a6e9c1e0320a1f05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed45e23f1a4b5d1bafd4f3789d0786c39fcb6e35acf8e17ee4063d91f5364db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf35456ec8632966e5e2cd2b6309bafdb2b3d11ebfbf7bd03419f1fe6044405`.

Constructs a nonnil Userinfo, retaining the raw username and clearing both password fields. A native bridge reads the constructor state separately from the accessors. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

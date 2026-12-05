# Independent review of `math/rand/v2.PCG.next`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../../difftest/math/rand/v2/pcg/check.go)

Evidence SHA-256: `15cd1610c70babb5314c0d8318133883481864849a94b2fef822428380bd2189`

## Independent review, 2026-11-28

Go computes its 128-bit product from the low-by-low multiplication and the two cross-products, then adds the increment with carry into the high limb. Lean makes the same affine transition modulo 2^128 and proves the zero-seed witness. The independent arbitrary-precision oracle and native overlay compare both updated words on 8,450 boundaries and 60,000 sampled cases. Removing the incoming carry fails all seven controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `11a3ba68c8f956fc13c2c56505ed79571e253fa40732d791d929454850569e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f78732edcbb83dc1a4872f11d290e8f8764c01e7b6a3987ff47a5ec8f52afed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e3bf3d55894f8fee4a284bfd19bda362c06d1811bc713784ebf75271c656434`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9c5af9d0c2f1a3859503809f32b899f03b56508e1bd654e84b4f1a0cb93d9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754fee3789629b4d5523d1c7530edba09586a56566d78524a4cc92e2ff6f87e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cae0839c408e3dda872bcd184b3a0d56c414eaedc1ca0a631c211be5fd6aebaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959d6aaab2565b8bb2b26c7590fb6f31c2936fed889b507c7384830a4e2c4d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63853f7461376762a1a6b1aa5a76fa05368d70f1ed45b6d9ef054b1fc2e6db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129e2f2455046b9f7c7b8ccf3e8c1d1938b8abb85efd8bb799a3438b2ee73c7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97acae4ae88994532ab507ec6cc5d8869c4c657b5caf076c71c12d483c02f3b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3eeda8b94855b1b8e81496d9cdc3dd643cd97695838ad2e2cf2926986d08836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `117a3e1cf8328a3777f755a5bb4be6939f8569348eeda0016a0a6919a9fdb4ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6ad116474ff7397ac521bd9f501ae622bbd9f3c41d8210afc07a7c031788c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f938368988cd41ac50097add0e3d4cbae2ee03bf99204b7fca69628d8561a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `511de1e728c9539f8abbf8484078e83a7d487443faba0259e2e2fb2012b60e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c11d95f715829217331289b8bd7945849d8d69eb7ddc19113384e711665b5a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f06e8b593b1bc6efcd71c80944f4a9599ce25100dcf28c4174298911defb821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6917f2d512ef8decff086a75e61ebd1bbb3fe7a2987a6862c99024af07229c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69f3deb1167346bd77822d78122093ed5ec5d2c31c5697205e6d24de20f46435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe393a551bcbddb33af0119312f35f56b722e3748238e229b2195e23373b467`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09fe9a375010f2dcc60a8074e83c0ae3ebd5825d3b815d7d8704445670b8d39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b2388c68af40519980be3e6d734a1761dcc1a05cc7a5fb52adeee6319c9153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54a68c195482345df9e78712f7fecc62b0eab8e9ace635961e126180fb42feab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `311734744dffe0e6919eedf2172ab0009c11912ebd7dbf9e70eca7fcf9a4fa73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fadcbe794c50b1f323d1ea9a76b04b1b4d2bdcb6bc4300e0c0311951cea3fa48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa1fb887c327f48da0cb779abb0135834afc4a4346284c9e3fdb50f1cb739c68`.

The native return matches the updated receiver. A modular inverse constructs a low product of all ones, so the low increment wraps and contributes one to the high word. The control distinguishes losing this carry from the full modular integer result. The pinned replay passed all 68,450 author fixtures, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/PCG.lean) · [Comparison](../../../../difftest/math/rand/v2/pcg/check.go)

Seven independent native and Lean cases passed, including a deliberate low-limb carry, exact capacity transitions, and valid and malformed wire encodings. Exact allocator capacity is outside the append claim. [Reviewer control](../../../../difftest/math/rand/v2/pcg/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

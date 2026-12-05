# Independent review of `internal/bytealg.abigen_runtime_memequal`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RuntimeMemory.lean) · [Comparison](../../../../difftest/internal/bytealg/runtime-memory/check.go)

Evidence SHA-256: `7f2359bd1cda58067e8d80f05caf194c22fa0031e54476103a5964efee2fe78e`

## Independent review, 2026-11-28

The fixed-size arm64 runtime entry returns equality of the requested windows, with zero size accepted. Lean's take-based theorem proves that same window comparison on valid readable inputs. The overlay exercises the linked entry on 5,125 boundaries and 60,000 sampled windows including aliases, differing trailing bytes and zero size. Both comparing the entire view and comparing too short a window fail three controls.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `8c0869274c1e83af27c70ffda332434786297d61e2bbd6be030110629db1ef24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dacac2ab64e33b3dcf74e015fe018ae8f68be4ec69e1c2e98b30ce954aa5f122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc4690d46c0d2b40420feaf69228b9d5821ec06bacc9f1d378d2fed071c9bb17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0c5e4a766358e624bdd7c8d3b4414737c2d7c0652d68e7c9212b707a616754a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b68148f45894d2784a0bf43ecb798ebe9be79b14832e9b5275d55880e7329dc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85517e3749afe83ccc6d8cc995faa8a10e394b2ff0f9cc55bc1362665ba37f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dcf71494d13a119a167d0b9639127d4046500c38f726bd01e2c4a8bd51a6cca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be904d2b512a4dfca93649390030f03a76973348910b6fc1375f6d49d39c0c4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f758f2fc847382c5ccec2a68de23fb083663c465ca2387b5a7fe6d037f9c5b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20465fd73e119e0c3fb4cb4b11913459bb10a195e62a1e818e463344536daeb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51110f9162fb3ccb9aba2f15e5f9f05120b73e606b4dbde1e73049d74599625a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c072e5f7aa4fcddfa836d9f66054ebaaaffe2653c360e18b50b1dcb4208a52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a2b140aa43bd53969edc798c20daf32a1293ecfee790218d53093cbfce7c48b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06c4464f7e020d606413882b37322c605d23360e9fda4b990066a09450994aea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `611cc569a18fd6a01131f2085fb2fa1b3ccb67e49da2a2154e2dbe56d234b7a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dad6365b6a2dbc8981456bb7891ba88876f9c4ecc7b73add441c1a25b4acea0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3add12553ff1bfb816a90f32835fde6a2dd55c84a0c646dc0479b99baef890ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bda3dac9d0facabe43bd9adb28b1382ec77ba03374ad86a3d49cffd830a40de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67289c1a2183f9588539689e5bfc45cb3a361492ae6585d8951a38effe5119d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c1ad5f4794def34648c43b99b590577cca8fddb46bd321d687dff8e57e196df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8eac215a9b49382c056596d8e957d876f0476ebf815759bf8049a7bf991965e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca82e5f45345de0db99295711e5afdc0027f09824387453a7bb13f999beced55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f24bc07874403ac3dce6ab7aa29f46b2c8e3ab47f6930bddab27fe2e21425df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78d418f9d6fe3e8b54dd6901d62ede19b113d914388da60d94329dc2016f9809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5f725bfd8b23aab882cf19631d1daf492d3317b1bed828a44eaf5b66aaa7880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc96bc79fea85bd69f200165abc16286ae78c2fccb5b26704c5dc9f47f162ab4`.

The pinned Go 1.27.0 declaration is linked to `runtime.memequal`. The overlay invokes that exact entry with readable initialized windows and a byte count, and the Lean model compares their corresponding prefixes. The observable result is true at size zero and otherwise reflects equality within the count. The contract concerns returned equality and leaves memory-access implementation details outside scope.

The author tested 5,125 boundary cases and 60,000 samples using seeds 17, 2718 and 65537. Nine independent native and Lean fixtures check nil and nonnil zero-size arguments, aliased initialized bytes, independent misalignments, and a mismatch just inside or outside the count. Comparing the complete provided views or dropping the last compared byte fails three cases each.

Pointer faults, invalid memory, timing and other unexecuted targets remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.

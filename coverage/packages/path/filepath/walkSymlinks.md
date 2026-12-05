# Independent review of `path/filepath.walkSymlinks`

**Verdict: FAITHFUL**

## Current revalidation

The empty-path theorem constrains the base case. Component lookup, relative targets, absolute targets and nondirectory outcomes are covered by the native and modeled fixtures. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `49cc7eb873a1e4e2e81ab753e210420f21335a0a48a25b5cf84a9923e3352fb3`

Previous evidence digest `d73df03201240f4255fd828d9888c69c1d33a61baa86ae371bb5a9ecda656f57`.

## Independent review, 2026-11-28

Go resolves relative links against each current parent and restarts from an absolute target when appropriate. The model follows local lookup and readlink outcomes, rejects nondirectory components and preserves the existing link-count limit. The differential matched 271 native boundaries and 60,000 sampled paths and eight fixed alternate observations. The control passed six model rows and native Unix fixtures. Lexical cleanup without filesystem interpretation fails five model outcomes and omitting the nondirectory check fails one.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `79673be0e179e58b308ee27431f886e806d5adf81bca609790a093d400c2c713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f2c84a512baeb9e610a346539258862b3878f06c24d31207a452a382f19df4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e95b29d0befe4872ecc44fd26c42af8246fdb26e578b7384be890931e74f041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73a61d7caa494588d6c862071b7b3a9b7ec1096d124c903e6ecd9738e2e4e79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83c18aaebacddbec99a9390c7cea472ac761430913b522a15db15685236ee588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9eb1938b3b58c2ed06eb1e92715dbe269e2eafdb6d601d8733107c12153e7e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2019f540bb32aa00240ffe65f1987d73a8a4f7d632a29787ef71379241cf0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab11aabd40ccb1a98677a3a85e79adc97ff7ff0255582da5459093ae738e9711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1bff973bee90d5362d15fbb467f68f63bd49f13c120efd12fbcef2801583280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b812e82679131c7d64ea70db81dc50dfeff72adb84b4a7cbb689bc67016d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e68dfde3334c2e87f9ed872fffd11e7c884a219d6517590e0e1d74c1f7513fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a41d40e5d8ba376483d9c24ec9bff73410ec239b9441496f9dce273754f8474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e3e4157f669cd1fc01d70208e7d9ca105b618755101368183375428b191a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b988a10beee9030e28d8b75aceeecf34acbfbd3a52a55f56b0ffd5c9c1329bf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbeb5129a7776150e8d73eb91058886276df9903da45a2d28078fe2794447237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1e6de8d175c77fd2bab18601cb5de6c3162f47e67d55d6c84fe47231e4b752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba050ee2773fa098e9af8dd03394e71ab5d6d215a47732ca62fe26343d8a7d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0311ec74402ada9e669017497ba1313a59bdbdbc4e145b94f1f25be0554ac0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00d2292edce8896181c7443c3ca5a7109c287dc4377df514023e834936fff40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fef27793039b0b3f9771fdad74ebb00ac1c8aea9c2179ee201705c64b415ad97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b3ca492d0f3a055a7e355f5f40037f32ebc1653db066b7f6f438dfc94cc6f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c66502b45cc11e08f788f129832fbef13e6d205e7019faff0e1f086613d5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baed943005e04dbb0a1997a680be9de668c24999ee10b5b3268aa90d28ca1844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f712cdd45de5657e32682cbf208e86e2a420ea0100b5fce52e33d711697a4736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faadc965c9d47ef8df21f38651d107b2514183cfdb415123438549062214c840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0773942b7d4106742a7284bfaad955da4a16e7b447374f66cfbf233541ddec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bc107ebace185773ba149a789516b0f1a2de796b39048fa64e0e6e7125e5eba`.

Reviewed 5b51289 against Go 1.27.0. The walker expands links before continuing through following components. Relative targets replace the current name within its containing directory. Absolute targets replace the destination root. Parent components are processed after the preceding link expansion. The walker returns lookup and readlink errors, detects non-directory intermediate components, and refuses the 256th traversal before reading that link. The final path passes through Clean.

Six independent model rows and four native private-walker scenarios passed. A physical chain of 255 links reaches the target, and starting one link earlier returns the exact too-many-links error. The nested target in `alias/../file` resolves to `real/file`. Cleaning the input first would instead resolve `file` in the starting directory. A link to a nondirectory before a parent component returns ENOTDIR.

The complete replay passed 271 native boundaries and 60,000 sampled paths using seeds 17, 2718 and 65537, plus eight fixed model observations. The claim assumes supplied filesystem outcomes and a sufficient model step bound. Windows behavior was inspected in pinned source and exercised through supplied model observations. Native Windows remains outside the local matrix.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/walk-symlinks/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

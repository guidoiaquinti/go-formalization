# Independent review of `net/netip.Addr.appendTo4`

**Verdict: FAITHFUL**

Evidence SHA-256: `502ef94f761ed2192d6d906fcbb4d61765ff62736e245cfb8aa22478008a5032`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71dd250a3ddd7ef0e7dba28aeb0cf0d02636c26d928358cc13d484aa6b8e938e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931ece633b26a8ac38cb9ac9024856e3ca404f5ea90fae36f13400f1966f336d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d325239b7a37a0bdb019046d880b4170868203dcc85e358d993960eb161cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff0950bb3fe65c4b22046a62e8a5908fac1bd4031f52125994d8a8d669a9509`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b64fbb5f6e2fb0c4c3681ebefe1c7fd1dcb9e6edd0c8cc9feaf40896917cb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `976edaba2117dbd4005461ddde4281320bbe53ff6571168b9985d2a2a99476a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a14b6a9a05dd9f96047a21ed45e433b554c32ecd27eb5dac8b9a230ae09a46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c06487e6aebc7f0d31091e4f057664159f9b9ad77c8f51441da609df01cbd46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54941e0e29f647aa49a0377defd3f6f6d4f3fe2b896e85d5501fae4f5dc4a1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99ac159ceaa979b72d6fa6bd320524c5dd4207e94118d6568355a0b3c0afc60c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49024ea2a3877959b2c7cb01dce7c20b64a87b96970751e863134c1f0767d853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1ea191688d883efe6c85a5cc454f12bcbe939d2c8d9d5493f9040d8cc13b653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ab5758610bdf449c5cd23015346f57ad1050baa8dae8d75bc03558a7926af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f14fa1fa4eada5c0c41780df835fdf6d946183abc4f1c73c7528f9ce898e8370`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a4c1eb6ec6e147bec38bc829caeafb7f9a42ece2b6d30be5e4874ba9b491893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `000a008707e6297f78380723e75f81d081ffeb0473f8901c980a79c1c5a7393e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1765f879b47d5e3fbce5ff82c6a4287030a2a594017ab7c4ca0dae75ca1934b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a351150248e50f18c49684dd45ad04cc6c04a97c32fa7c11c67bd55887933a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031432ceb1271831494bbeb0f1d15a39ef77a22fee27a46a4211e4c48403204e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a57093ff0610b2f81c931ff8cdc111c18874def78b9b3f7a6d95c88b76aabec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd1c3e543f1469f271b8a1630270be363758c7178cf39173d0b3faf4308c8ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e3ccf70c9055c47d5de5124676faa7150b6ba74fcbeadff648d61ef3391abce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `619e10aa060aa466db0ec45545cf8b07ae4b86c02d5fc2eefddf79026bf2bfe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f188cef8f18103ead243f6b2406163bde36a52ba769cd8914493daa5265b1b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53a6c46633febb2b7d71d8155c6bd60150aad4964035a517a851666ee3df00d`.

I reviewed evidence commit `f91be9c` against pinned Go 1.27.0 `net/netip/netip.go`. The source appends decimal digits individually. With one spare byte before detachment, the pinned private call writes the first digit of 255 into the old backing store.

The direct comparison on darwin/arm64 checked 3,584 fixed and 60,000 sampled observations on the declared address family using seeds 17, 2718 and 65537. The independent control checks four literal rows against pinned Go and compiled Lean and rejects six deliberately incorrect observations. Scope covers reachable addresses and feasible append buffers. Exact growth capacity and allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/addr-text/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source interleaves decimal digits with dots. The control checks exact digits and the bytes that remain written before reallocation. The differential replay agreed on 3,584 fixed observations and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5708cd20e202bec0146b6e71af2a6d92d25818b260543208ac98780ffd0f8f8e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

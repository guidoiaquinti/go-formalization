# Independent review of `net/url.validUserinfo`

**Verdict: FAITHFUL**

Evidence SHA-256: `80c7b146507fa059aa8b9e8e0352e8730b492411e2a66905192b3db9def310e5`

The source iterates decoded runes but accepts only ASCII characters, so the model’s raw byte filter agrees even on invalid UTF-8. Go accepts percent and at sign here before any separate unescape validation.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. Rejecting accepted delimiters or accepting non-ASCII bytes failed fixed rows.

Previous fingerprint `092f52e854f0c8d0d9717ebec2149f5e78fee4cdae4ed8bd479d2d47ad954977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb18695b7b8257f6bc1e48f14df2ed71c5165fde9c932479d6ed38b7762d5ccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9150b2dea2391e4a4cae065ecb49b1a56dd79d93b014c6df0ec2f34f8c7d8c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1396e2151f01ee4b695d497b0b740e549c4b6bb97f36687b7cd0769e6ab5322a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b090c65be195080e65cead26cc41df3aaf7b6ccc038aa9a441ff87e729bd3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f83dd0732bb79cbffab4fe6c12c88bd1301933828274375daafc5578754221d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f57a79da6422f568eacb186ab5198eddb305c2260a94423d016e7616351d1a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2c22f1516bd373811eca8b5e446e01e206def3ad48657070be16379b46237b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502a1ba35410141e01e0b826f48568b11ef7fc67ae6b6920c1c77d4b349d5a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77702b98303b7ad46fed0a390dfb769af507a54d0855dab5f1998ca89a08923a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e11bde628beb2d0420fe081e4a1013c350c8ce82eb8a334b6cdce6aff8dadbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5773becbe99064e4cef6b49fcee658e94c0d2b8e74ed0892f73b9842af2d1ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a85b9e1ab253146b9a580c5d210bebbf14833fecbf25dcc5212cea01d21dc9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c48a44bc30bd863c97ed412898c91aefdd6516d81d0faad897d11aca14f4172`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be150c84c3475982f60e5e5a8949e99ed78888c95fdebbced673639fa7c8723f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e3b9120b000e578b99c2756e56d2f3182517fc43a7a2762ce06db7cbcd4c199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ec3c685b39342a043b0fcc922b8daac84412240b73e68381214bd40609c658`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4520b526bbe40ac3d5d4f01c47279e780865a4165ab403338bd142041205477`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47032691fd636f331976e2d7fb2cb87b43286cbf2ef6877a878783d53d29b659`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7ee826e1b28709954303677a787b41bc12448fb3c1b29fb5a495e9c000815f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecb3a3ee6dcd89584426c278fa9d389aa46d414f05b07d93a8dcd7e33d6f98f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83ed77f6b57080339db18479e9195147976b27228edeb16060f227e0a77bba8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b33484a4bbfbe141a1bcaa49e532c6642ed904661de9573f28b500f2314a5b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe695b5190b7e97565fc00c73b038ddd7a8cacfb8ba9dcf00ffcbcc06fc460aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb38eb65884c432a924d3e852509d51f748348006735b07ebd9ea79ea8181dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c25700a6083bf538cb18ff3966a2a58cb54e00dd9272481fb8d6eb50d03733`.

Accepts the pinned ASCII allowlist including at signs and percent without checking the following digits. It rejects slash, NUL, valid non-ASCII and malformed UTF-8. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

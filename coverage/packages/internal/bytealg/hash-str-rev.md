# Independent review of `internal/bytealg.hashStrRev`

**Verdict: HOLLOW**

The registered theorem reduces the reverse model to the forward model on reversed bytes. The forward theorem set supplies an empty pair and one collision. The reverse claim needs a general composition theorem identifying the reversed polynomial coefficients and the wrapped prime-to-length power, including equality of the powers before and after reversal.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `29557aac50f0865d1fc9995a0903ed951abd0ba455b033b93482f0c4a52e7821`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RabinKarp.lean) · [Comparison](../../../../difftest/internal/bytealg/rabin-karp/check.go)

Previous evidence digest `a81f231c2642dfa303b184ba04eba81c0e52339318e30be8d3cb52e6b5526863`.

## Independent review, 2026-11-28

The Go source visits bytes from the end and uses the same wrapped power computation. Lean proves the result equals running the forward model over reversed bytes. The differential checks both instantiations on 597 boundaries and 60,000 samples. The wrong byte order and one-short power fail six and eight controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `8287e66ce851ff04a2bed769cc89b2be0203f76e0b98067691f6a151ac255f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2d202489cbb91aea1f802cb2b56c1ee866f042e694f68c774448a3d38a35b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7affb64dae443a881ab2fbf4542d4fe8f556b9c976d042b34d5fdbdaf4309f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ee695520d3f20766910915e40767ffaa5875e28b2edd6ba2932e2fc85a304a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e537cf0a4869ba794d3fe9a9f965ce215dd0f6a78bd2cab15d4606e0e836b8ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a206dd7569dcb89d66356043a1f8e469180710263ad704fdfe9a267e1d8209d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5b26f575ce73821accd5694b43533d7aa33d1079a1fea396d123e98404a2dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524d083e859ab26ca37f1058853a962f703c6f9bbbea30f3ca04da4f71aada22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa5f3ad2435e3e530e99b68f75ed40938bc12967b4ed4b8f26bf326ad75e253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `343faf979d1b6b52fd3cc492a0a6f68a548bb5d4a61c2083b10d7d62e34a5bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb4b614b51695eb7693b92da37e9406ed14ff16b76bbcba1e5a18ed46814223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0a57ec71aa833658e5b3342790dfa13552ca1f7608f411cc7d784499d3f7f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec472392216245e6ed20db368c454079170c33f6d48600452b784401abc4e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc29902a53fa61b0f9f2d5168c9f8605f553354d72622376daf4101a62e2cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1ae8731f9e6ec714e8601e7891f81929d06e245ae55f8572182a96208471ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de635961672aa46b37f8d6dfdeac581e78fd1764f6a0a6f4191cfd3da4f3676c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b2465142515dafbd07393f4ee0e3645648235cf2fbca1973daf4e569f9bfb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39d2e4515c562b2a810fafb39c6f67cd887eba7ffc6e39c6c3e99574b8ed6d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9794c2abc8eb7c73e28ea7a825dc9cc84334328e3991725f96be5ae2f2022cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02298d0f1e4e6279e19f31a2e3a17c951847b1ff6aa9443035bf31750090b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35e98ba7666594a077bd9e13d4e6f24b1ea4fe28dda827b806e8a5b0c90487c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81eb5bb9ff766c5f401bb40366cb938e97d51e9fd4067081896c735e08b1f66d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8edb2f121b0502c46e9588e031266aa954bec6ce02f6dd67de1399b1bef2fb54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce5da74a3c54ffa0bd7f5758f2fa82158a8f0526805ebeba5ffab9cb28aedd5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e1cade2d29ca4bf2f8e75cac9c582fb0af48bbceffad0f8535fa1725a6fac4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b8f4454b00171cc06b79db34d825b1191f72ef5dfc0fefaa20b4d2a4379506d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aca9226c166804b1cf1083b2806762077c54a949807e2e8ee578a9fc7169b48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79685a400d7ac7c9fbe24cad5e7339ce714ab5f65a973e6f45ebf48d57d9b985`.

Reviewed 1816c15 against Go 1.27.0. The reverse hash uses the same byte recurrence and wrapped power, traversing the input from its final byte to its first.

The shared independent control checks ten pinned native and Lean cases, computes hash coefficients at arbitrary precision, and reduces the results modulo 2^32. It exercises differing first and last hits, overlapping matches, an empty separator, longer-separator bounds panic, malformed raw bytes, and both hash-collision directions. Rolling past a collision to a genuine match distinguishes byte confirmation from accepting hash equality alone.

The complete independent replay passed 597 boundaries and 60,000 samples using seeds 17, 2718 and 65537, through both native generic instantiations. The claim covers exact arithmetic and raw byte outcomes, including the bounds panic class. Timing and exact panic wording are outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/rabin-karp/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

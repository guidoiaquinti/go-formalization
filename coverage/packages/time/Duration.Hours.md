# Independent review of `time.Duration.Hours`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `859f52af07160590d1a4a639a19ed305889709c80e7318d2206083d2602a2bd7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd167e3781565ccdf8adc3b242f9c28ba2fa25a35519fd9f1c09f6fde6299640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81981abc9bfd2c0d119ef594b23041cad5c15fd9eded29d5f03599e13e596dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a879e9fa8e59c6f91de888511454b43124eecf2ccc0aae4abefe0778fa644cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c693d15ccc45f7affdb25d8236e0c1b68f41e021d4748d77ac839b5cb8060ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b88dc506304412a4aaa86e570c01b1cebe1ae3078c1911553619af8dadf5cc48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a50488188cdd2c4129c9c1b83e7a79451660df0369fecc26ba834457921c3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b0cb768fef511d37eedc4f0cb55d0b2cbc6e08c3603062a554fe03267a266b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cdee7d870ea46e323b45b3d7c07a3cb17b605660ab060d01737f5d088e77948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2505bcedbf265cd81aedaf8c30279be3c7590697c44c6ec6a4e2bb7deac3cab5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee7bcda72e781c7b87cee0ecdadb64eaefecfc0d1f7266830a83fd95d5eea59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c293f36fd14d3401973433ad9a6479c5ecd370930e44e8909f519d66af3f032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd60f42b0af201dd5167331ba101b0df3b6db29c855cd6b0685b63998321d30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5719a08260868504fd39456166d11cad71ae661c5366ae6315f37ec88355219`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f994583db8ba982f526963b8ff655ddb3b180852fedeba7a3cca2f13eb1de7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df8e55f05e96b012a0c026670a19224f30b0753c146f010b9ae63b748f762b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c561fdfa86270573d5472adfe083a86c8782aefcaaff1b4e12cbe3b24b36241a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115485efdb49785d17f5f63887c2be98acd194c57ae2834ef23f2d6a10aa5925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f44ec783597e454db058444c10bc44beed4ae61adffc63f993b58a2a98211a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0780dc947f7f6ff7c6d1c1ae8c4c627a8ebe932f64d10ee204356aa93e08b7f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a4aa2add826f3fef96278f7b6017a7d199a9644ee20e7942627e711d0737a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc9481604d9900f62bc68328794ca19ef7d80792a52584da4da84fd77edd799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b995bf9c0861ecaaf9acb600d8ec43a0aba52930144e54840be89b965863257d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6000b4875192c4f066e411cd63eb972aca7d58dcb33c94c7bdb973791386f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cf5d570c3eb0eafb44fcd2b75b4a4570127260eba911c90c28a356dd27e2c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e22f3584f35cff8f4fbb7821663d154959356125da441557d4ee039440c30c`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. Go splits the count into signed whole hours and remainder before floating conversion and addition. The quotient, remainder and divisor are exactly representable in binary64 over the int64 domain. The theorem states the two-stage expression and the rational differential oracle checks exact rounding. At -814638300595526980 nanoseconds, converting the full input before dividing changes the binary64 result.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model splits the signed quotient and remainder by 3,600,000,000,000 before the binary64 operations. The literal control rejects dividing a single binary64 conversion of the entire input. The driver compares the exact raw float word. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `53cfd10c4ae60d67705352408828fb1bc59033de294e26407051082fd1915faa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

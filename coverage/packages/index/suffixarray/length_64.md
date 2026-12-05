# Independent review of `index/suffixarray.length_64`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general proof connects classification to exact half-index updates, including the terminal zero, positional packed byte encodings where applicable, and unchanged cells. Replacing the terminal zero with one failed the universal proof. The comparison passed 69,841 cases per declaration using seeds 17, 2718, and 65537.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Nonnegative signed 64-bit symbols and suffix storage. Length-matched text and logical suffix workspace with representable values and additional preserved spare cells. Unmap takes the actual LMS count and a valid compact permutation. Malformed internal states are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/LmsLengthUnmap.lean) · [Comparison](../../../../difftest/index/suffixarray/lms-length-unmap/check.go)

Evidence SHA-256: `a1088180658ee028e62f4ad039a056ab47e7f6218efbc1dc25d0ed2bf3b159f7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca4fe9aae0dd3fa44b0a820ddec3868af8fbcd3afc0773622bdd611e2742117`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `124a14c7b0a735d7f489c87723160568938c5f617d9b91f1feb40a70aeac5209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96abf640122a7a3f701edc0e10d79bb8b45811a1f4b493506adf0d4aad777450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751fb0cbb4778afdb938babcf48a047aa9daf3008714ed77dcef8b65c4c9ea70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9655247c8a66348299c33113a69f96567db818eb6b68d53fc2c55174ec564aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350543e0ca14dd73b057a6c8713e0a808e8ba7f9147cd9d8e3d8bd2deae61fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d24fa9aa1709682e77190273bff6b7d8e9063c3fb167ef7aaa30fcdfdba8288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `035e8cf407d27033a880f180c3a6a6f535d90ee1ba6e249e65946bc36a96e7e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `529ace3bf29c68ba6fef58574b1bd04dc88bd36d38fecb4d00fc0e6d15bcb640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a8c95a62f1674230865c7819d8920eefbfdad1e3cb75e9eef0620d04cf20f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66052debeb2112c003bbcd24af7d44117299344756682f5aa214893d945af4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf215f9ea922eb991db494b3a4f3d922f8a30d6c9b9c7d72082bf78bdc7679d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51d5708b827b407876935ec4a36b9a2e957d88c0846e6d847828055a8ed617fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `663cd0497c67570a8aa7589f30f2d11bb7a0c706882871c84a6df631f355f271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81de4c6d8fbfeb1219da9660a21b22cca43b24c14376e823de507e9f8a349a5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80128a745e44ad2f8127d03b63de64cd1db6573ee9281e474d25d40bb1982d2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6505525e5b29e801137f2dc8e4f4927eb7e253bc95d2e26c129ad1d6d0bfcc42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd5cf5b583f35b7d65f39bd7d1448710a2bbfe4496b867c0792c07171ec394a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26cc4ebcf67c8f9beb8520b3e553d0e8907b0f73ea941e999bdf3d3fc9ad4f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62e00b811676ad7fffe681695074b484ea00965b0a80a2ae09082a59e546c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ee0deab78e9373847d723d24146fa158860f535dda7bec3c3228e64739ffd43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16f0f71132f692c35317e2a6bb990f2718d39c8882aa01608dfaad01b90423db`.

The pinned wide-symbol implementation stores ordinary lengths and terminal zero at half-index slots, with no packing. The control covers 3- and 6-symbol nonterminal sequences as well as the terminal proof witness.

I inspected Go 1.27.0's `src/index/suffixarray/sais.go` and generated `sais2.go` and replayed `go run ./difftest/index/suffixarray/lms-length-unmap`. The pinned native and Lean comparison on darwin/arm64 passed 9,841 fixed ternary texts of lengths zero through eight and 60,000 sampled texts with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/index/suffixarray/lms-length-unmap/review` checks four fixed Go and Lean rows. Three rows reject the no-write mutant for this declaration. Evidence covers valid length-matched workspaces, including retained spare backing cells, and valid LMS counts and compact permutations for unmap. The wide native tests use nonnegative scaled bytes as symbols. Malformed workspace states are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model stores zero for the final LMS start and the inclusive distance through the next start for other records. Nonterminal records remain plain lengths. A no-op length pass disagreed with three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,841 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `499c994291458910716fa1f76f8b67389b874df98fd7d2f6bbd4a1bb88ffa30e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

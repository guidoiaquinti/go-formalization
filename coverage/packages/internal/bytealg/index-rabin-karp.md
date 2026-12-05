# Independent review of `internal/bytealg.IndexRabinKarp`

**Verdict: HOLLOW**

The registered theorems establish the bounds outcome and one rejected equal-hash window. A general theorem must show that rolling preserves the recomputed window hash, successful output is the first exact occurrence, and minus one means there is no matching window.

The registered comparison and reviewer control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict records a theorem-coverage gap in the current evidence.

Evidence SHA-256: `6dbec9f6fa95afbf0b2a64c7cb5e4bd12b24f8284d0727030f5b15cb87bc0e55`

## Previous review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/RabinKarp.lean) · [Comparison](../../../../difftest/internal/bytealg/rabin-karp/check.go)

Previous evidence digest `3177557d82764f6d3452eb2977e6ed13e5a00a955558f7c5bcceed1915057d04`.

## Independent review, 2026-11-28

Go sets the first window's hash and rolls it forward by adding the incoming byte and subtracting the weighted outgoing byte. It checks literal equality before returning a match. Lean reproduces those branches and proves the too-long outcome and an equal-hash nonmatch. The differential checks 597 boundaries and 60,000 samples in both Go instantiations. Trusting the hash alone fails two forward controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `09eba5bf2b6e6abe42f813e280b2f2ffabca8fc59600bb39c2098671420d26d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9e22f6eb29f9492660b8e0a8230546a1c3cee36218fd37183658083d21ac2fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2db6162d1b39f2a7c60f360dd41aee4ac0e640fbc2be3b11045eaa4f7647281e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d57d3440fd2b4b9d81416cea20626428e174f2b5cc1c676628d391594e90838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb693f73f4bcfc567ce8572b4848bab5f6afeb432ef72ccffdbcc9dd193fee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b8276d93720151fee05e8045932f748e338045a0e953afbdc59d182d7364dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a14034a575f2ecdbef14c7630b273426ac0600c5ea29e6f47212bd850cab79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e65199de8258478f72e06e37c2fa33191d25ff4e7b8bbd5f5efb539e035ff7c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9d31485a234a50cfa9de0ab1ef6a2af3b863a9f6304d27be7ffd002cc30cad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d65a044bdb8e128d80d5706df532f283495311ef067b11bd85faa351e2dfe79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c084cf6d807e50da63b6b97200aed0431fbef7b270ae6fdeac23dca568dd55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `553d91129db6cc5ef1efc3a5f8bbb33273e00886662252ebbc9bebcb3df9da7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88cbbcc6f2a7e93b123f9ecc0da24d3768c27335492ef75a9f680c9840a66648`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4eeae0a5ee03a0ea8a6e9105abe3df119f6438b97a399bd70a08e603d02f600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b3aa381c85fd229f23a251b9f08899c457ca29ef9e58d4ebd396f08a16dba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e4a72a03baa2d8e264f17da92b57b4d673a0f9e709ec41870609aeae0ea7b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99076334f3d32f5abfbe75dd03f0d270b20173bb938dcb0c815abda724d485a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f456f5d6290b24769efbd7663df6e41f4c98e93588af0f2877c83a59b6246057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c997cbdb4d79821efb69d09a33d1b05f88b8a4458f4075cec5e01e7b13555d7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a232af470a382262e450e04ba40ee3a74fa5043c244221fb6e5d3799fbd4d232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92b7ace3f2f7c63f58d25723ef3525261f0553ecdfba8532f978a69d274eb94f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f93658917d4da3bec56438f8ca1c814cff3567c4d752f671ab4f82c486e14156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d2f90de6abbd57c3705b9f46a6b9e25ed3f5630620ecc11caf0578f8a1ed9f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c9c949d23e1e0a7f9aaea4b1ed667c117a581020a3fd485dcb2b893c8df9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afcb9f2b69646d068a60257ec9d8602c2c76365df5105f7b4793f12cde6175e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17e0c0a3d12bd726ba611339c8dee7ed24f077942380d403012dbd267717672c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd301d29af2c90f49f0950c53b897b9297cf27ad3b9215f28cbcb77913a4265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b21bf921a4fefdc5dd948971185cc713fab477845029f93816f983b32beb7f4`.

Reviewed 1816c15 against Go 1.27.0. The forward search computes an initial raw-byte window, then rolls using the incoming byte and the weighted outgoing byte. An equal hash triggers exact byte confirmation. The scan returns the first match.

The shared independent control checks ten pinned native and Lean cases, computes hash coefficients at arbitrary precision, and reduces the results modulo 2^32. It exercises differing first and last hits, overlapping matches, an empty separator, longer-separator bounds panic, malformed raw bytes, and both hash-collision directions. Rolling past a collision to a genuine match distinguishes byte confirmation from accepting hash equality alone.

The complete independent replay passed 597 boundaries and 60,000 samples using seeds 17, 2718 and 65537, through both native generic instantiations. The claim covers exact arithmetic and raw byte outcomes, including the bounds panic class. Timing and exact panic wording are outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/rabin-karp/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

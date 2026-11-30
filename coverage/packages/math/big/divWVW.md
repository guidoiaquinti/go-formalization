# Independent review of `math/big.divWVW`

**Verdict: FAITHFUL**

The starting high word participates in vector division and is returned unchanged for an empty vector. Dropping that word changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the binary long-division oracle on 60,864 rows, comprising 60,768 positive divisors and 96 nat.divW zero-divisor cases. Seeds were 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered properties. Five independently derived literal cases checked the Go and Lean results, and the restored driver passed after the injected faults.

Scope is valid normalized words and magnitudes, matching reciprocal, high word below divisor, and separate or exact same-start quotient storage. Partial overlaps and malformed states are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/word-div/review
```
Evidence SHA-256: `3c3d4107593796508775d56d087d9be820535b0da6c24667416fdfaf3f5fddce`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `01f848f23c2d1344d1cbb77de08d3a00a75625d21df8ab13d75fc5e3e018c4ed`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df88326c439111a94fb575337075a27385b511f727a4dce3b7d2467c15accc14`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cbf45c31483d0463fd45f78dff77e3590769ae6caceb321518c3b9882179de35`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a84b82a2d63895dd44a8f32637aabd77a7157f1a5d7e2270188fd1d6c44ecfcd`.

I independently replayed 864 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `65fa02ed5d8aa1f80e78088c42e86745ec14490224d11eeda9260dff62170997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28133cbe6e7d4689b95b5b268cf06de03f7bbdfd29c1ada8395a0092dcfc327`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78d5c8e24a7b8cdedfd3a61ef779252c09d595cd002f7728383318d128004a9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6493238eab7bd6c920d0595c09ffadd85fe5b3aff7a753223f5f2936b80b5ce6`.

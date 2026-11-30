# Independent review of `math/big.Int.FillBytes`

**Verdict: FAITHFUL**

Evidence SHA-256: `5dc6ed6c1f9e5e9ecdfed12909f8f5e5faeb50a4e529757f807e867345ae08d5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8621271aa13db4f74007d4d06d5f210c53750716cc28aad5bc44c1b7af2ab3b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f79bf55f21c21c6b07ee3537eb421904d528d7e5358c8675b4ace81e3cef5bb9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `87440dd9ee7a3f281255a81d6d4bf4db0a5d77309790590a395b7fee2535dffe`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `acdf5e6b8a389ccf1145780bf224aa68bae68de0237b4433ddc6de6ace0f51b9`.

I independently replayed 768 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `c33cda1d15c63579a9c568f821334ec53a2bec6e5b2275b1831ecbafab07afc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fafac0d53587078b9e3fa38423fd2b5f3ea260de779fed959b4d6cab0a75b705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0af8291f80601945c08e1b981fc984819edaeeff660a6f58e4d459fe23b8446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af0341c297469afa26608a086240d5a09f98bba31b44d268fcf8930dba49980`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66f6aa2b72e4031bbb7741a9a03d68c957bc8cf93cdb346a6cbddaa6d75ebdcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9dabb35c69d71d75393ed3d43d2f27e115c5b69a263bd1fd853e41405828719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7628c6c553ab127904cbc32d737c3effc5f7f12ca3fb5fb9d5be248a8f9be0ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c8a2c9122a6d5c73afa7c81df9d6d768c0204a834c3235134db88cb49193b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a11227eaa9db8c10756636dff91b5bd95d05ca069f4b59ce0a7d2aaa5464996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc3453e9a9cf3612768691f7156736abdbebedf8c177ea36fb84f087c1294627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `113b24dc1cccf5cf92eff940b54553931f80dbf7bb553f8215c33d4fb59b7e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef79733e55dc9f6b80ca5ee774334ca3f0a24c07efa3d946bf7fc46938e9cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd0cee820853096a98b8953c1a6883ae8d3a6327ca06d1a98866ed62fa407c34`.

Writes the zero-extended absolute magnitude into the supplied slice. A short slice retains the low bytes before the pinned panic. I checked word normalization and retention of original backing for Bits and SetBits, unsigned receiver assignment for SetBytes, and big-endian absolute value encoding. FillBytes clears and writes from the low end of the magnitude before reporting a short buffer, retaining the low-order bytes that fit.

Pinned Go 1.27.0 and compiled Lean agree on 768 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise little-endian word order across a native word boundary, high zero words, a leading zero byte, retained low byte on a short buffer, fixed-width zero extension, and a nil zero destination. The reviewer checks reject a changed result for each declaration. The review covers ordinary bounded magnitude conversions, identity, and short-buffer behavior. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-magnitude/review
```

Evidence SHA-256: `Evidence SHA-256: `923bed23a4114e1668195ea476e46149bfef7574999d79477b91521d6acb3ae5``

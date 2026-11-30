# Independent review of `cmd/compile/internal/logopt.uprootedPath`

**Verdict: FAITHFUL**

Pinned uprootedPath uses the empty sentinel, retains ordinary paths, and expands the leading $GOROOT/ when configured. The fixtures reject pass-through on the empty and configured cases.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `153e988db49a221e1763340a1560dd5c90bf42bd382a81bfcfded6fd3fa64f59`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `918e170a23214e378d043b66616ecb66c2c162b3649fac93aa71c8b4909de5fb`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a3ef157c7774e1c896d47fe5ed521845b2cf79520f20b198fb4f7fe4c664ef7`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `0b1a87345029d01842b1c025f2b86b889fd11ae217008a6eb2a758cb9a0f78c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `441b3a1a1ee2e63e3d32629789674b1a9cff16ea429f22b334dd14263f3e40ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cbb3f85cbea1851765c6394181571b78f01008763ca9e36e9fcdacddaef0cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31f4465391a6616975747c76e174b319f68c030135e2f7f03bb66a8add775321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d330cc39be5680fac8375131eb9a939bbae8f54d21a61ce87d1786c36d79eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d352541c917c89c83bf13e09f2622f8fa9ab70e4b3c955f216b3f3cbe0680ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0488fff83977ca38dd44c68326c991ad3ebe360e18f085510d6b33d57f9bd46c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8397aa047816239c6a0f6e8c6078948d42a1f1a82c1f6738ed156895faf7330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `944b512e3b966d86ff6d6826c8f35f29b9100331b3aa6e178bc4a14f5518c911`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b87d28148cf56712da22314db717b3a1a05111763b6b8665daa3a3a4e2b0d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b541b21a9713eb8937dfeb023ea79630c9b656764fa4702cfde789190f20d8d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `390cbda618ab40b636c71ef6845e2b5152703cb77f5e15fbfe32f287f0106750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf57c3ab7512b58af1967892e6d59e58b1cbd44cf325cc25c0df241f4b35f3d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2109da55af8c832529a8177f17fdf35b355683ab54cd4767d1412dd8c1a152f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e88afc2970ab045e89e5f58b2aa294d59ff5b9493999cb3cef4cf43cab08f589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a0bcbe4f4727fb7f9b96cc58e2e9db90c02c0d7723eef8d30e8bc6a7197d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba2bbbe8f69c92b8fd8ae623c495ee7df684921ac2fccaa5f917140a7af81ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71f974c94086f7b98aa84abc2f10f746c448407d64db1f74564c8b3de58aa1af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac53f3ba96ad331b5c066f1af54a972babd14b6eb62fd455e983ce7b68b402fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90903932a5157e4bbec5ea476f4307b636e015b623bd6a9562823b0441e0a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d01c5a57210b283541b7275882485cd0fe57f474b0eeb15ede1f35d7dc9b9ce`.

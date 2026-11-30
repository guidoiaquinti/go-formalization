# Independent review of `cmd/compile/internal/logopt.fixSlash`

**Verdict: FAITHFUL**

Pinned fixSlash preserves bytes on slash hosts and replaces backslashes with slashes on Windows. The fixture rejects the opposite host mapping. The Windows mapping also has a kernel-checked example.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `7b1536134896e2dcf295f1812b441d54eab6ec1aee52d2aa108b790d6f8fe7ef`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6eb6d8d6a03f8156edec4ee15e12a327c239f5eda46b2da679001dea7661d0a8`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9766ae1c4dda2ef431abf7dde007aee838d7886fe9257c2b569897972a66d8ac`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `390f5478065b97ce86c5819446ef28512d9865e13988c0cd72216652f83ca9d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a028182cffa5b72c3d4cf2432bcb7bea96699f4f70dc811ca3fafb3b818bd021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56918055fd4ccf3b3277b7784fe8697f18b9404990cd0de69f6df21775482011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `855c39e9d0c0eaac1a57270031f05beb715010ea708937aea320fc7c506f3c8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e2a5f99d685ffead9622bd6a7cb7a061c7529f95b21bd2a5a2193c797488bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78181ff502ba7d9408a19fa99590ab672724db03b0bcb14967af2d01132daedd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bca3d92104a61962a40f6fb185af6302b0da3e7fc16e02d41c463a661edb10a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d82be4be8dc600fed5b687a771206b9958ab3b4eef9aaf3ad776bfd00bef3df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9f3d2670595252139acd9b95c13a9afeb5845e5b78fd57a5b25e17ee6d759ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3578ac379610ed7e16f9685bccacd019b613e0de14e3c107282ac40a61bf749d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5ebcb886d2a49938fb0a78d886c35a53e01cf7d464f857b762175dc3529289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec3ab8a6853f6c37561bbe002bd1509e4504e938613f485832e9870a5d05e0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4b3da29ef157011bee8b4f5543dcd5ac325f005a4e4b98f8510d711f04c75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bee98f39587e39309d38a0c931496264caa325679e784efb02669a8218fe2f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5f084871ea6a6b63483b1fabf193e24be6d069e826a55380515ef97e81b4514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7526654bbedf28df05e6da2f962d5bcf724abcb99a6af0b7907d28a1283ecef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ccc2ee71159ec088023c2b828d202b7c9865dba4125a16f7afabcfe7dafc7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f2dc13ba4d17eb4654a1e9cc0d363fd7c9ba89b8883c71655d5b9376c159bf5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cecfe4e0aa869e4bbbd659873bf75aead093802062344122194bb12d6fbf84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `471fa162c083d5162e67715fe58f51b00939bd916b56e2ce746003e1153c88a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76f7d553f4af89c5f301b0776e9af096a4df5a0220b8e431011400051bbd0dcc`.

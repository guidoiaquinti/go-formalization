# Independent review of `math.archFrexp`

**Verdict: FAITHFUL**

## Pinned replay

The full `math` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Math/ArchStubs.lean) · [Comparison](../../../difftest/math/arch-stubs/check.go)

Evidence SHA-256: `25a1b793c4e3532394d9aa33718c1e4ae9ad361a451a6e2ff508cf6a9263f7fc`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e30704127427a9afcbab77b713012f9cf23aa3d0fba9b78e76c87efbff33008c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a4770115197321bf6776b52c301cdc9fe7d9b02b74cd7af79cef9de10be31952`.

I independently replayed 24 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `cc3e3b218c86e85063e54bdc9781a3e1890b74da9adbf3be19d10d45f7558ee7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c739a4657b310da126f47a04379f71e647a9c426bbd88c518abf5e5f8982be94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `555e4c1fe7ef0959e64c677858c41a42a7daeebc034a3b6e3050e2ba8c9396c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `670f29002060c1ca5d12041ba08c6d9bd259d30e26c696e8f597aae186843f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a85184d94fb9a07db72b59727a3b9c085a236d33d6a5886626ef315e194898a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f5727aa897068fe5f643498388db2040b06eaa9939f4b8e46172c3f8ca66d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d67847469a9ef6d7662671178079e6898eac19cf13ed48c9c314530d4ad9f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245bd2b0cf30e3cb3027a2e490afd307469e6e8401be8086e323aa3b29e35faf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92b19a0cb71987fee0a99e199fb809ff113508047006e815812f238de4c2367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4288ba9d05dd185fe69ffedb01e4f84065e7171ae711f7a9a1f89a3f74aabc9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c674719df865c06671439336c64d50f86ec07f603a332634b6f521761905769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac943846e07cd9af789f129c04f421d777249a006a28e42a9450827123a3fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b60b7853fb3d6154e0e8ecefce1dda255f1dd0400cc4965f920cbe6eeec668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9787daa4213bee91362d5fb71dbf748ccaafbc55eeca482337a210e8d663d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `131c812b2210ab6216f113b2b507721bba63ab04e43daff44012fa4606ddb101`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51312dc08ef37a227fa7397ce61850d24fa9ef9509a0107f80636b85a65f8d4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ea76c213e1e82d7f2cd737108f56971b44a48d70a4d9a22f742ba055798a43e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76899eeb54f4d513d4c9a61bec23961359538f2a644cedfe18cb1701c63b202c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1907a2dd37d9800c9ce3717a8ab3a39df7c76faf28e240aa79c2ee34cc0ad1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96d4eb3d810d17ee9e4f58bc819546f7ee55d4bb4c379b5850d9d88def339af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c48a287c2c1b95d5275a25a7af7623b22b98987e126fda7e9bb7ad604f34124f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d7a64de9a0579a6a67c16c76cda97becad9fc58b1b6065aec0ea172b32b4d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f7a8688db098de6a89f519855e16d1c6b9c6622fd4563121e5d3b77492b51c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e5deb338da8dc379e4ddbf7b644896e4298fb49889590cbd3a3f89a39680214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8762e09d5195e649731e229f1d551ebd20d0f8e37a5729da527b853fd6cc05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4447fccc9b21f0ce9aee13d22851ea17ec428b46a84085a2bf37b0b7f5d0e1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `579850f2279cdc363f50d075679a55a8fcb4bc5207a4784f625119d671e37c47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e37e58802ea854bb7d23d4be1f5922f6dcde4c074c38eb785349f5272574093d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e36ce1b9bfddd7b40ee669aacdfd6b20f76dfc030e2b9fb188fe7de98c98a62f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c1dede7da66d4a5401aae0f29a907fe3b67f22b6b3162da3d680a120587206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b708775aa49678cc744d3439a04e6fafe161fd89cab9d80e8deeae29bbfbb8ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e244fd2265d643bb3b74a9c2406c1390df62595462797298df12690ae495086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec1f5383ab990b9618b25f71bb73c5f2fde58dabaa96b8e8b75eb54df5cf2fa`.

I checked the pinned Go 1.27.0 declaration, its availability constant and
the non-s390x build constraint. The function body unconditionally panics
with the Go string `not implemented`. The shared independent control
parses the actual pinned source and checks five operand rows plus the
excluded s390x profile for each of the 25 declarations.

The author invoked the exact private symbol with a same-package Go
bridge and checked the panic value and availability flag on darwin/arm64.
Each declaration received operand boundary cases and 60,000 seeded
cases using 17, 2718 and 65537. All 1,503,048 comparisons passed across
the batch. Native non-arm64 ports and the s390x implementations remain
outside the reviewed observations.

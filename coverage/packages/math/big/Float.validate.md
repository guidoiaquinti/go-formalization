# Independent review of `math/big.Float.validate`

**Verdict: FAITHFUL**

The pinned production constant is false. The panic precedes receiver access, as observed on both a nil pointer and the native fixtures. The debug-enabled build is outside the claim.

Pinned Go 1.27.0 and compiled Lean passed 61,950 rows on darwin/arm64, with 1,950 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed six literal rows and rejected six mutated diagnostic expectations. The scoped kernel audit passed the three registered theorems. [Independent control](../../../../difftest/math/big/float-validate/review/main.go)

Run the control with `go run ./difftest/math/big/float-validate/review`.

Evidence SHA-256: `e8dc215bbf87cd032048173a4b09379bd196ce78035655ec757c17a3ad67d8d1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f4a460c99f82b8d3fdd490079119baa9242ebe2542dc159197090ff7f8a93f0c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47bcd3a5f50a0132206252893376711aefe4ec6a82861a7c9f6a9bd3bb583faa`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a1c3c19bf0c8b4409621a338239c93c1def9107423a0b912b64716708b8fff42`.

I independently replayed 1,950 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `9d3cad0f0d3fde8fdb92ec37f636b49933d5be001ae04af386e977cc41f81bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04130d06d6535340d54107febfc9c0b45dad9f0333420bcdf6fd0d2b3ed17c3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b11d4c1f483a333a734c2168683cd716bb9e71d66d2d0dd6012c13b32911a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `024a592da48ddfebaeb77591429be8d8e2049d66e4849eb5f3378b00c850d248`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ad3de8b722beb72fd2d3e8b5777b00525f36ef132f3539fbfbf40d810e5f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76fdea240a81cbaaef2e1a705a9edc1a1a01d6beac17291bb6c7f308c7e7b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05f91418a8a1dd63aa37a091c4ca156830f06d8b5f4d5932843c3fa6d035790f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49b9b86a619257a600b381842594a4ad0852c098199750f12a874028e489194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `365e59aaa90fd80fcd99632c6b594bdb13ff48188e058f7cb6c6c2d0bd40776c`.

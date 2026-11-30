# Independent review of `math/big.Int.SetBytes`

**Verdict: FAITHFUL**

Evidence SHA-256: `0a481aba3feeecff5b43e9c2e8eb845f1fca5d4cdf855139547b682aff04120b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b662bdc7a4701c4c1b8791c369e8e40768888b48b9b4c6a415dfaf6c91df9132`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f5ca4bfe388033dbc014bf1744a29f59f05ac844a6eb4564bdd5bbe899365bb9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a98eb9b3a0f4e5d4e93da1f0088ffe6803f9882bbfb92277416753694b403b7f`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8ce3c4f60b5be8d2da2e3a274ad61e558ba80136f4103494f0075846830d4cce`.

I independently replayed 768 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `6831820c91683617ccb4080e3e601a942a27129b84d89ec7902a8fc86efb62ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ec953e39e6a69b153d0f0779256e99448a4b2f1719b7dec82081e0653bff25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466371d61491d03a25916fccddf74bcb816b276e1c44fd81dc35f16bbcfd6f05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46b1bf00efa0eea743f8efa40e69601ec6aac3134f37b973bedcbe7f4465cd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82d74953a78b7f6aac143dbe6e5ad949c1faef9dc44f379a432cb1a5dff88a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e61f29e73ba7c4508e5a97270b380b01ca4690f4ca18e2d676e66be030a1ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eccc7008e1b66988d61946ad4ba93ab1baa2b65bec74c545cbd74bb268a071d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ea2373f2a4f5815aefc3dc30f2fa1fe7e23aacef80cd40a11387204220f333c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9b616151804eab8f3d92ecc2e9010783a50064d6e4796d3d4a0547252d14c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `632478cda513994029978f2006b94d234f89053b9dcf6c505ac8777ca9daf9ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `299ef24bd06129c1ac77a82b5076cc9b75bf91b3e6135068f5e1af315d5e4a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdff62a4861900bff99aba3efc689b4b29977814d89e7991773fa45566b01c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24fb98bcdff190fdc2ed7a521098788babcd130979593b9d85175dd1f2d2e044`.

Sets a nonnegative magnitude from big-endian bytes and holds an independent representation after the source is modified. I checked word normalization and retention of original backing for Bits and SetBits, unsigned receiver assignment for SetBytes, and big-endian absolute value encoding. FillBytes clears and writes from the low end of the magnitude before reporting a short buffer, retaining the low-order bytes that fit.

Pinned Go 1.27.0 and compiled Lean agree on 768 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise little-endian word order across a native word boundary, high zero words, a leading zero byte, retained low byte on a short buffer, fixed-width zero extension, and a nil zero destination. The reviewer checks reject a changed result for each declaration. The review covers ordinary bounded magnitude conversions, identity, and short-buffer behavior. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-magnitude/review
```

Evidence SHA-256: `Evidence SHA-256: `abc1124001f54812ede99b79b8d9c0c36720fbca54d96cef722cae690e5d24d7``

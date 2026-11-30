# Independent review of `math/big.Rat.IsInt`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The independent cases check an initialized integer, a reduced nonintegral fraction and the integral uninitialized zero.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `d6c15443f658295cbf0164a21c78c3d915b3c0e567dee6f6817757d10eed32b9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e103b252f0293a7d880ab66b587566925b98ff2b28b10df9f7cf52665d615891`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cc55b49693d9ae57fac50960d9d060aa5013d6a650e3f27230b3517f1c322e0d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `134d63c718fd36a39125066b2f69d1a0886b54b44ff574a36547adf86baba156`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `dd1a44e251446ed34632727bbe710607b785f6e4b04165d3e1ce3383579d4d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874a0133677d39bc0babaf0cca64339fbb8160af67075781ae9cd19bc83d5818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25d61feca2013ff51676f4bf0355ed533282e9604be33f797b145713415fae83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f800cc9ee41bf33b245df1b9e1c3b3ba740e33099410dfe5e0186b39ec1eea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c63133c4ad5071f60d996ac79335974ff47df888ecf57d7c140e005b4cd21d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c651070f725fce426485f236fa4d299ab63a427e8a1b25139f0656141d799464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c322b01af41b40cc668f3e032b95b19c084a387bcddf4fd371fa9b7300f599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54cca162f4bae4d637bd9dcc6fea2ab08083e76a6b131d42972aa4d7c0063893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c22d78e5cd5d9af9b4cc203bf99815023a2582676726742495f7f07c8b723b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3bd7776bba67764d6e39f3830e9d51062c379bbf5aaeff61587668e082bf18f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17634d71a95aaab4674013a0952d5c0a1722b3064487c6ead8e4ecb0a22a1100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c7f70c34a6b89a518bc52159cc188284a7239f1c039b03dab2a3dfeb55dc406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e553271deb755a4bcf2a2c1d44d10b6a1ba398801112ab9f6265453a430cd0ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `785aedec65fbb1eeabd3e0a1f883b199cbe777e9ff50038740214169c01cfe8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b10dac894fcb956fc78e17dca08818fb6b49c857bc5949ae3a4b80573395cca0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa7b195eab095a1c71a30562f45c5e89a0b05ecbbaf2ae13a26f80de283aea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5906a27e7d9a7d1d53eb158c78094d0cd8482dee4b40a3ea4b7fa1b2bb0d32a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `262f73da76c149a3ba6c949a66b557b99c85187cd67dfdc26c12022f1f40c0f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `779cf755dc369d03373504e650ca4c9fcaf826d820629a7ea9dcd7fb1e36a839`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a965c32659131db507a81bddacfb20daa3438c10f4e532facd9770a2c47cfdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa265ec202069e9ef9be732f99d24a9d5dc563d3b04567bf63d475dc9fae5db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `573b2a42b88e24a8bb315611d0bb3ae4c536adde0e21f1054f63d5a9bf591aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc9dd45f348959ac06bb5b25b3c91c2b0a0419a43f9d43ec02f3427f3a7c1dd`.

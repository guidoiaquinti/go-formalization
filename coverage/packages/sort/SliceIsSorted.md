# Independent review of `sort.SliceIsSorted`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=sort` passed 34 differential comparisons and 19 reviewer controls on Go 1.27.0, darwin/arm64. The native evidence checks reflection or reversed dispatch, exact callback order, and propagated panic values within the registered scope. The reviewed runtime behavior includes supported nonslice kinds with a reflected length, as in the existing documentation finding.

Evidence SHA-256: `7da3449827f74d0f2f6738ff5d5a536291718ccda4f29e53b15c4eedc408c700`

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/ComparisonEntrypoints.lean) · [Comparison](../../../difftest/sort/comparison-entrypoints/check.go)


I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e0eca4b488595dd5f9a32e0a0a157a35ea851062f6a320651e6056917eb5ea42`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a0f7ead613ab5636b1986ab98e1062b60252f354b7ed2c86197ca9cd9dee76e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f42b938796e0b65239064853a2497d32ca1359dab6ff00ae2ddad7834e81bfdc`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fa96954d58d05d6e71a8f622afb7508985d2feb1504a1dc0d91424887959446c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `15eb71e504aba26b914b720363c16393ba663ecbc01ee93bdd16af9fe4930024`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `980b87d347d408a2abf6af44caf29061035820aeda0d511a4afcc883378ca675`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f8bafd8707f306db404fb1f5f0fb1f0c896cf28a9389b8ddee0ee5b5f4963393`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a8b230f741c652add74ef057cfc7b43cd31f119c989f5a1e590645ead8602567`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5395ce10645c7618f5e60537e1a81937a4cd9a3ec089d21fc4cf1665c1025c18`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5a7cb9cfe3b6b53428622b28386cdee0c250fc77c665c75e174d859237a92f68`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e013a7775bc86328761967d6fc71d27b8b453c7cfa881c4cf978156d679ca3d5`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `232bc534e8ff7820191a4e9cc4f05453add65c16a97e508ed56ce89891efe27c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c42f799d658ccaecfd80d0ba95f606699e748c65d19e791ae2fa5b24d19b2f7a`.

The method obtains reflected length and checks adjacent pairs in descending index order, returning at the first inversion. The model reproduces the callback arguments, invalid-kind failure and comparator panic, with native checking the payload.

Pinned Go 1.27.0 and Lean matched on 2,920 fixed inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on darwin/arm64. The shared control matched ten independent observations and rejected three mutant outcomes.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b2356099b24b78d36852747bc6d4df9523ad33e9f801c5f1552fce7d257b27a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef9d906f6ff599bd89e392cbb169d70986f43a4cab316283496d1cfcb2232c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401207260c0a2b76d8418425fa21943b804f981fa80d83ffc445add45f92bd65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63cf2137952b88476db7881ad6264ab1d8f20d106d0b78d23ccddde0f941ac70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f48365ecb62a15dfc6b7421efdc4d4d45fca38ea330b40e8670477c97ca127f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc3588405a263e2e1337edd5a23c818e27e0fccbb743e3851954da36eb74ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c1a71aac0030f05778b0bac38d348ac744119b4f78729a1643495f782073ccc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa64e697fabf2a4690f1be433fee06a8601cd37837706eef46cce759c8e22b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a94a98a61c81f4d45ef5d2877bead2a3c3e16a14e68406a3d85dfadf4457b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77976f134ab5b6b3e0abb15c15edbb973b26aeaadc6c1b0cf4c2ef9dac71987e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd7cf0dbae13ab329025f99e70dd326731410b9a2072d2b12da9a1693a692025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `267293578305cc7b3a256c013887bac7cd952b250997afd1e753128b67eb6cac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03b8e1bae6894e1e7eded6a1036e786bcc090fc997dc59eaf10991cd14b3d0ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f9a8da5c6e0b1b570ff5b93ab8fc85c8009b863d43cc2eb72fd755af1c43c19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b5fec65c4631d9d92be30c5caf41e1aa0bfc41b7f4d573c3845ea0965a5f6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591f0c8d5a38c9e95171e0987a297a5721d93a1df3447005b1de75519a8b4cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3ecfbe8d3df00631d2e7b7e85025e36f63bdd2d14d14a56ca4460700dcee97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0da8621ef38cf9e77ad18931038adea81848edb2f917e25fb1915514dab5563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c030bec16c1a23a1c4353bbc421430fc849ef741001bf1afa3308ec361c9f76a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3426c807c42d195d0911bc812a5e15d5a7ebdcd0f32da169a24a9f62da455454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `271bbbd76bd2833a59cc3f123fb3624b27f0702f955cbb1e927cbf9f01b83127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `321326a472d2cd77ee8a53a2f6e321652a62d06149c646d9c5e9e06a9eaf41f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e783e7e899c3f5b142a7d10ec87b8f1d51f3c3ffef9854db43f82b9973322732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ac12503a34e76679e4dd41abe031c147c74f8788b6cca9300acf7f1177a1eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716600f559180242af68781404ce7ac82b5d42078eb7f092ce1a087e0b453e92`.

I checked the pinned Go 1.27.0 declaration against the named Lean model and same-package native comparison. The source obtains the reflected length and asks Less about adjacent pairs backwards. A true comparison stops the scan and returns false. Arrays, strings by byte length, maps and channels are accepted because their reflected values support Len. An invalid or unsupported value panics before the callback.

I ran `go run ./difftest/sort/comparison-entrypoints/review` on darwin/arm64. Ten independent exact traces matched compiled Lean and pinned Go. The witnesses rejected scanning forward, excluding arrays, and calling the original comparator in forward operand order. The author comparison passed 2,920 fixed cases and 60,000 seeded cases (17, 2718 and 65537) for this declaration. [Reviewer control](../../../difftest/sort/comparison-entrypoints/review/main.go)

The domain covers the modeled reflected lengths and indexed comparator outcomes. Concurrent collection changes are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent pinned replay

I checked the pinned Go 1.27.0 source and the registered Lean theorem for the scoped claim. The comparison passed 2,920 fixed cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. The registered independent control passed and rejected its mutations. [Model](../../../lean/GoLean/Sort/ComparisonEntrypoints.lean) · [Comparison](../../../difftest/sort/comparison-entrypoints/check.go) · [Control](../../../difftest/sort/comparison-entrypoints/review/main.go)

Pinned reflectlite Len accepts array, channel, map, slice and string kinds. The theorem characterizes a successful true result and invalid reflection. The native control and comparison also exercise callback traces, unsupported kinds and callback panic identity.

Previous evidence SHA-256 `57986e809154f5d318a520e2bf03a551dedb416cd9eccc65287f973d5216fb1b`.

Previous evidence digest `ea6787fa931f3f1ebcfac7f03e999d928a23928c77afe909781ebd97328cb831`.

# Independent review of `net/url.URL.UnmarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `6a51b488c8b0418ea6915ed30898a78bbdb7af8ad52592d70aa40b5f6ae54e9b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e76e7ef58ee55a328cf4b098c996aa309e3d4726d395bdca4179fe4290c0583c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e36c804a245d889a265de8d28e6bdfe60acf6ea8a7adacc1ba0865f65b113604`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1a1f800324418a0c9a781ad3a561faa407877356f9e9fc44288ff7b3d02333c4`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `48d0cd100ad6d48a6eca3f54dd6456c5dc8b8f627d8a144c69f1a44c874b1ca4`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6143917f309c0e66b18912c289ab01ec68637e384319e171f12f2232ce43c85b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `942528e342bfb320f1192f92a2a198221bd6fd8b9bdc9b5c54bcfcd269ea6efb`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0a56eb41b4d1c441bd09048307f1511f08c2217f86e79ae0a4e7118f5ba5768c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `92e107b7bb275072fb1ad32dd64dcd5c6fdbfc0b163d558cf3de8ab4bdea8ba1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `33ff63c312eceb09708864a072caa5cfee6f9452f7fc68f84b687f726d5ef74a`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ae80f00065d13bfc56be704cbc1228a7dc06cf19901cf33df410ac01af6bdbd6`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `435fc2112fb0021585a6780eab800198cc66a960e31b876874f5eca66993d339`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8f57a536ea50eeb4b3ba9ecb9af4305a21fe535dce517d41b3e0cfd9656bfe2d`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `21ad31034d75e07a4789d42cb32962d5e553534b3ad6697cc8707c9a2bd5c2a9`.

Pinned Go parses before touching the receiver. If parsing fails, the error is returned and any existing receiver state remains. On success, the assignment replaces the complete URL and faults if the receiver is nil. The Lean model takes the delegated parse result and proves all three outcome branches. The differential compares the actual method with a separate Parse result and checks every projected field, error type and details, panic class and input-byte preservation. Parser internals are outside scope.

Go 1.27.0 and Lean agreed on 68 boundary cases and 60,000 sampled cases with seeds 17, 2718 and 65537 on darwin/arm64. Pinned Go passed three fixed reviewer cases. Clearing the receiver before parsing failed one, and replacing only Path failed two.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/unmarshal-binary/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

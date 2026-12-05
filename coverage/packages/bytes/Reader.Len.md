# Independent review of `bytes.Reader.Len`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderLen.lean) · [Comparison](../../../difftest/bytes/reader-len/check.go)

Evidence SHA-256: `50b73bda2e416fc429a4d2c8aee408a4e535fcf3ceb446b56285a82e43f4828b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7cb8908040abd911ed71b3a90f01468c0ce4cb5a5ee0e6747e11273c89ebd29d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24e2fcf5fd864e1deedbd1e92a149d2bd14da6a57d921e14192b56c3441b144e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b441e411eac57316b2348487e232a42b135714a52903cb3e11a22bae8d62cf14`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2cca0e821249888042f8697e9bbed6e3be88adce424f4a558ec07ba721266edf`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f179aa177c12cf5bd776ecb9c25d82de8212d1a2396bb392ff8057edad175799`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `72159fdb28d25fcb32aa32b44ac689b734f997718e126d19d2136e78d6d4c866`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a932f6ce712f821f4ba8f98090bdb91b79231710bc5137a1a271655418a677a5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5e4643c2a115ad2668e3c51f94b67c6261d2754b8be3c81373a5651c6d38b27c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `2ec61726a4129f9e2566e449700c659db66a14707b12a2b41b5fc99dc11d37bc`.

I independently replayed 2,278 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `5a5bf23d73bfe23d51a219e8d25434c85f3eca0cb720015a1a40d2dcbe7050f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52271d7958492e664a21f354ba6ced71595158adb350eb6ab6e0a4cb99029996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a00c74f6b17c035f8ce79995694890eacafdc1c2adffd98d77ac278428591c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7541180f616f83f91bc6c967a9d6e68a63af04549ba026285759a54dd6d76365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d8cc7900eacb6ed88f60f2bebc8a071ba8612d53f805ae35ab35176bf04697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `719c1a66536d5d5121f2ea22608fc7842ad790ba3c9298af2ed1c79b7a685771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c4c9f120bd9b4aef015c64bdd440423912f7d54923f6de61ed1d93e1b104f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b8658ff4739110fbc376f7e0eb2e4349c60d2f71809c52c387f86e1333a121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e2be11bb23c9a1293620df3489773957d4e76c06ee6b44322da7daf0b44ccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e13e03305896521697ed15667a844ab21eea0eb9c86fa0b8e010ef4d6117226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c187bb52ae60f9a5584dc3b858e5183a9f74651eb600ce8bcb77fbd168db2410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87857de91a33173fc1157045e3ac216e0143ccb76423e71d2e546edfc30788c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fbf817eaa7a03f549739c9f00e5da9cd3dfadd99ae6e4761d587a5f1e2758ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dd403cb1285dee30da806f045e7a1a6e81f6ffed16a7b1d074baf9f755ddcae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8c94ea1802fcc1d026fec39995c20fef7c5c4a7eb83680dafb6dc0efa836525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fe324cf8fc7461ff19c48ce8e4d6721294a0e1a176dd8efe4d68abd0ab14175`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51f4521b7b161ae563b04ac8cef3b5bf622ac631e6cb1ec3ed9243a82c519951`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f96b0d850cf88bc10992e7e47e07fc13fe1d560d5888f592df0fb42eab6cceea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5a57080f3efe4f810f66fbb810a79a27faa6692f8ca00c9d9988157c2f2981e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4795ec480133264bfa04da0d38e67d7b87469ec82beb2a5e35be61ac941036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b6813e9b84b73711800ba6436704f98bab7f27d28a344a17e4af6bf03b24184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a3b08ada4ab25264bc5401c1d55c5324f617299708fff21d0d08cbfeebe3577`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27e36418385ab407af18e0bdefb58b8a7c16de5f38c4ba48feb2d6bea02c099c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535712d66f1e8d06017b689631d092739aaddb722a2d01fa87f857985b748cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6053fe0e3b50e346aecb12ed7a7f73cede6f681ec4188f34ed351b87190d8e11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d9879a83259b9375239954edbc69c503bd037b57912a39b022b800ff45c606`.

Pinned Go 1.27.0 compares the signed reader cursor with the original slice length before subtracting. On public nonnegative positions the subtraction is bounded by the original slice length and fits in int, while positions at or beyond end produce zero. The routine leaves the cursor and previous rune unchanged and a nil receiver panics. All 2,278 boundaries and 60,000 samples at seeds 17, 2718 and 65537 matched. [Model](../../../lean/GoLean/Bytes/ReaderLen.lean) · [Comparison](../../../difftest/bytes/reader-len/check.go)

Nine independent fixtures passed for pinned Go and Lean, including signed int64 maximum and an offset that would vanish under a conversion to int32. The native sequence preserved UnreadRune after repeated Len calls and confirmed that a negative seek does not produce a negative cursor. The review excludes synthetic negative internal positions. [Reviewer control](../../../difftest/bytes/reader-len/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `net/netip.ParseAddr`

**Verdict: FAITHFUL**

Reviewed author commit `0dfd0c8` against pinned Go 1.27.0. Go dispatches at the first dot, colon or percent byte. The control rejects interpreting a leading percent as an IPv6 zone. The mapped address case verifies that embedded IPv4 bytes remain in an IPv6 address.

Pinned Go and Lean agreed on 374 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. This includes 48,000 constructed addresses with independent expected bytes, of which 36,000 are IPv6. The scoped Lean kernel audit found no axioms for the four registered theorems. The independent control ran four rows and rejected five deliberately wrong outcomes across the batch. Run it with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-address/review` from the repository root. The unmarshal receiver is nonnil. Zone interning and formatted diagnostic strings are outside the claims.

[Reviewer control](../../../../difftest/net/netip/parse-address/review/main.go)

Evidence SHA-256: `1596458b9548ee760643c4e52d73d77d9b5ed37b1552c04c9fe89b536b3af1b9`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b9ba3eb0c1b97252b3d440bc4d7498e46127d8bb02b3579e7764b3b3c8c8f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cd2c8945ebd99b290e2166f4c8f5038df8a74112c84b7ec7c75b6d982453d3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `162aa7a0ae3ac66e045bc0be8d20a31f6ca99c1b90a049885889aec99c89074c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff2f41e84fb2e0b80bf83caec2d1352bf7c749e5a4b686d5af87eae2b8cf2689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc700ce1656db0255a27bf6725afdaad7f366238e31e24ad3375b47da8c43e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39a50e00b03df25d9010db1e3eb55ccf4dfac78e53135525f1138f5da7f7215a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5a76b876148775be7499c8e362045decedc70bfaf097f5c0f679a0f03a76b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ac6994376bafc18e30cf909590ac86c9b830d1f7a40197b08cbee92eaf4f9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c4f7bb657884700542cede40e1d06b5499e0d80b03fa9eeb40fe6d582bdc33b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `257ed51a2b6832b2cf0a06de370b84ea1d8687265b0022131050c8a36c0a415b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bce286e40cb4dcbc29a523922ffc578e8185a21ec46d2e049f75b01658ab86db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7def86af2c0c6b470198d8d37af6e6c1871a72550e83d5b6e7b667cc1afc833c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0def5d87bcc1b0ab624eb536c2c809c6c6442a5b3aeaf4e899b8d572e9c5e6f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ea2406894c31fc48121788084eddc2aa8d8ba36c5d2b26a898990ec5507053`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e080a298142d8257b36c996091ff0f89530c91db1e7484dd7be3617413afe870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `213bf75cd14f5a3d4ad6aa9046d5004039c428ade672d43c593760d73a2778b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `105844866e95e9e356a505e5db22ba7e9648f5b1d447e5c2484550f7898f898b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89f8dedc14b512870a24ff740fb19521aeb92f722961707dac10d97f4af71e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `110a81fd3c35c4639b8496601186842122d390db65a422fa207f24468020e6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896b05a8b138434c14a589615409dd026759b49bfcc3db8e97e5fcfe157d84da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c401b7abf7f04452448e6bad1e994910e2decbdb990182c0876f7862809d0da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7893ad421c88e261c778ef90ce15b750d3ac1583e4840414c3b25e660f5a937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ebe280826d2dfeed4c7c46f7e609d654af90dfa632126606ed9a49dba56db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f945cfb8e6f817977790630d18b26c059b89624b6e2578aa97d724f15f501d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc970528225c1fa6cdddd434126a531896f535d8ccfec0caa3802d8b98ebb118`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source dispatches on the first dot, colon or percent. Sending leading-percent input to IPv6 parsing and converting mapped IPv6 to IPv4 both failed controls. The differential replay agreed on 374 fixed rows and 60,000 samples across seeds 17, 2718 and 65537, including 48,000 independently generated known-byte addresses on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `ae5f54ef8daeb0d9fee12431037084d0d53ac014eb7741de2d2faf4702e08f7c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

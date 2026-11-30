# Independent review of `go/types.object.order`

**Verdict: FAITHFUL**

Evidence SHA-256: `e6915d8e1f18088be7c3d62a51d32384b42e4b1d067bf9b2f923d1bb81277b6c`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `95b1ba8b5b943fe718bd2909acaf1735919bf93892f693e4e1014a3acf7ac861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fce3a9d9accdc5f757520f5ccbab8625511c94efd37da30497b9bfef7e8d2a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c375aafdcfc6b7336ac2b219841233f5ae6acd3a47e4a68d36b02e68b6bb9787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd142e31e2f1c1b4a9535a920155a172b80b11086da1016396708914370894a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `972bf90a8c63098874a3c0fa9f32900287fba03d51daff1552b1ad92f8341367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a982eae0d21efcd373da9c7641256ed808863549c494ed9d13766ea35a96e717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83a6c8ff7ba20bc9102f434f2ba1a5fa97d258c179c7cb76c4e1e170eed13b25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c426046a0eb6636c80c9418c86333f74246cfff8fbec9a1e8ea996f9678d1c85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39effc2d22b68ce188f43707b62554b7c1bf2191ca5182a3d6e8b803a32e2dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e462e9b7f60fed88e425178ac165195f0bad08f5d1ae1b36ee74302dc8dab6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2490e43960f04ad44666412965e5f13b14ce0433a2782768e54d58839406a4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36e2636867e46e6ed18c640bd33090e4cd9a3bc1c3dd7540defc2e4b6a4ed56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b4bc411be1ac3dec80b1a4f0c9d970abba4fd81b78a1d43d6f265bdeeed563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1427f46f170b24e2119283b08d73a677f0a547cae85895b467f79158d606565c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86fd88cceacbbc7262b23fd0e52e9b9ab273edccf1e99214418c1059a35e63b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19cb6b170d3e03f218cf6a164ddef2448e24cef6f1fd2073778d6bd0717eeab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e72f0b70aa202312f161c2155d5acd05726ff049c1e87f0aba89a7fa61673541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1a0543217d4b3816cf8de044bb4efac2d6f6c7e2546abd84a517442b1a7f89c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf1e743a0ab20facbcfadb92e23d38cb1ea248be23455c414c932493cec8d7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72274db28d8324624ebfb7e05ee23e9a7de678090536be58b1affbee4088b43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a394dac562b3fef9452b0fe7393ddabe7e6c6845228d55124ce8bc7ff9b162b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43161d8254a21f274c17a7252ab9ccba395cae258296184e43c5788becb20bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aed2d5fbf80ae2b576163b01e2a0ce42b997950e94a835752f4e1fd124c709e9`.

The result preserves an unsigned 32-bit order, including both zero and 4294967295.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 3 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.

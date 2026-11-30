# Independent review of `go/types.object.Type`

**Verdict: FAITHFUL**

Evidence SHA-256: `a8026bb1ef526a3e46cf2a358d584b1bc981bcfb9e8c2ef32657ca16305bfec9`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `18ae55e480ca5f3bddb166b447f2fb4e322080b824340190149d9ed92973b2b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc560c9c1f3c2bbc122fdbf84eab3b9fa8bdf7f1177932865997d6e4cd145c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a368e17ec0c728162a451dca5e253744e8e4ae8349c73ffac1d90de20005be24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962e78bcccdfb4d5c32ddc2249c5e84ce8bcc1561530ab3576dcb2df961c34dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd0dbb8536b99a2b4b870b554e851073a36c9c41657306b59266c00e73cbef2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69c2bd3c0403270f7e67457045fbc055c064944f38393c3e33ee1cae3ba13b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1bb5bf3fee6ac00483f2b68de27f18b772aa2e0193647b6fef06dfb6948d692`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b23736da5747d3ecffc19af75db0602e5efc41416cb803f5e115e2f09c6dce30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1419a6fbceb50f9013fafa44d732a4c3af7a16bfc066c8edd5594b280ed4545`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f3c92541d2c81d3bef2bdb841be5bf360becf84cc476ccb9c6099ceabc733d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0ff3eaea162db642b3d7e0d8cef4aacd4d581e08931c1aa6dbb96175ca4c793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb530c65dc373a72bd843f49f0d6ed338047fd4a8f2b01ad60adbe64e66b697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da00e1eb76f051e71936853f103f3a985b30865da2ae24e26354d381c983c081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea712bb1eaf0ba49c89072294637d4fa119b1841d2d2aff24db6b43db2a59ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a960acb4a859034d6e7f53382006dfd7efa5af737c5192eeb68bf0b49da7fe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `445daf96c57ac1a50a62c17191f5b887a002ba08638b61561fbec89007dc75a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fca8d30670a924e869290aac9c5722f7a5be14846526327e18a507ac7679b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `946ce79a03e3c5294cd78eeb0a8361fafb021cf98465eb03404637fddd5ce391`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1357a7ad92bcfe00fa741d5dbb1bc2ff7664f0b07d3765618e7dc5aad3f726a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd176f9bb518adafc802b926e66157d26a64242f6e78597769025ae9f466897`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6889f3be9f318074a7073425fa9ed4f94cbd299bebcba6e7e730ab7e095799b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `918084b4481295903fb275deb69193e44f2ff059adbc60f8c8e361d4c24d2bf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef4629134f05a612f65e19733c638e00e48e379ed107378e1d9d717ff6b180c`.

Type identity is preserved, including a typed-nil interface distinct from a nil interface.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.

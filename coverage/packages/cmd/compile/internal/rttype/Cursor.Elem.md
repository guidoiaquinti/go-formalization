# Independent review of `cmd/compile/internal/rttype.Cursor.Elem`

**Verdict: FAITHFUL**

Evidence SHA-256: `dc5521250af4d1778a8b4ef8bb2bef00522f061ea73d928afc605429e5a79ff7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4b05000668793b6a16746b05410ea6a8195c22a2fcd27b3ead4d53c7c10d1fce`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `30176f1d829ffaaf70cec9e83869b0831fe4d7ba607535a4911428bd6f1df583`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `f1ed750f2807800f1367a01e781fae2a12f9fb6b7e9667b8823c9f1a092c5654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abcc57499775b164ebaf3d6cd0b896ee8321039403c8bacb4c00bedcacdefeee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c57dac4c6ec1b809d43d4d2d52fcec32069fc9ece9d45b7e73187b6517e4b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `726bdcea6a2674a25166abe3674bb8732f62be1d8c9c88fab86cf8bbf8fb6962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `373a5948c63fb81215b996ca8e252c557f4d38819e9496df7b768d8129a4648c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dde5646b0de8f017e92a6a311a57e76603bf1b13441983a97159231ac05329e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b015904d6e84000de74c325af7deb91099eefb349b3e6a11e7910196c3cd9da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aeec9365a169234ea09f9f4b2fa88aae8ed2644b4a9f73904993440079ecbf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74081bfccf0f5aee9abdbca153dadd330bc0d8964d33e47506a96ea969509b0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `184d7e804ca51863901add9cd1bc8f5db853716b48229c5240ebc4eeb50737ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `219b9c6451dc720bb5e4ac4002fb076e9c845d1df1965a0feceaa54b4dad24ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c8449288b86c0d90ec46f09f0d82902efaa900829f3886ec33f0af546f589a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27bec5460e908402a5a429ca2b74b3164152d715a636cb6e0a00d2ae1b9fefce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e8869b6b7b2e4b881ab31c9c10aa1334a2255ce4c2d259ca914942b4cdb0134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7231e7df2d5e40f7fd749e964b9808b1205fa52a97d38385577fc955f15402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb374ebf9f7c0333f4e3889269135556081de8a7767c351aeff4d9c43fe35bb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f93786a91dd57281e79dc8c691a054405db78153704df07e0ef114b18f8817a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b359e1d8992b72eb0cf741af66679f6299b9b70dec80252564309a6d6cfa8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6da913287405b7fd8eb9cd02ea55b00715c6811188e6b8da6bc51d597981119f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8f472dee115c7dc37d84fa1ea6ac038342464780eb77c3b0eacaca91b0eb7b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f5ba36387665ab66e03fc568004421548060ec4e079711f8929776bede6da7`.

The array cursor adds the element index times the resolved size and changes from array type to element type. The fixture uses index two on an eight-byte element.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.

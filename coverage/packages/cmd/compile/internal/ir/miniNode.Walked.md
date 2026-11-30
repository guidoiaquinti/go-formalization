# Independent review of `cmd/compile/internal/ir.miniNode.Walked`

**Verdict: FAITHFUL**

Evidence SHA-256: `e14a0bb3cb04b50a7943b73c6c49fde83692d81e214e4d37466801a8a5556372`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `6290bf5e43389bf3b678aa908a6e4bda0972101150f4376f63a48d4adec81cd4`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `5bbf4ff68b82f17ea319b0b709b154b53e5f3e179495106d77cbb74709415d8d`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `70b958efb1ea627c18b8456ee145faedaf0a58101ff68f9d95f44ec14f71ddfe`.

Go tests bit two. Lean reads that bit and the overlay varies it independently of the other flags.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `0360f563b10b091e1c2b17ddc87dbf9b0a878b4eddb6a527a6ce43e9c168306a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff63dfb09be0499394083186674c9701de8e8a4bdeb293a8cdf6a8a306c337dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf43613ace70cba328058ff312665271b36a978d794410de3da4142517af6d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a09a96308ff2f132d41a08ed0e2e875abe84995fe46d1c2b5a5d5ba001f9d19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0488ebfd18a3ee57f268287a15d3b4b99b14ef15fbd72c6635de0295d458057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdade84e58e3e8f3473b4b3e34188d1c1552d84cf2672728a0c47a2b3b09584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a89ff8886664d636f3e89c2b20474b617f9f21e09789dd9791e5b566d4b87685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8db18fd86908dcadda4589c631e1a4c59b863c876c549484a21ee660f4b12503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37b9d65ae8a12f788519afe9d28f9eea1739b2517a98d81f18d039c8a825b4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7d5dd35b93a033e5e5e28456171bbdc820dd4e9878597eaa6e09862fc83602`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84214a21dcfe7e793832960942ccaaacefb86c34b336ed2141316a3ac5b8057b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73bacd75332af5393b453a9162ec12e3ef30a482c48a4beb968cc05650570eaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ceb9ef8a0a0f480e5332ecca6823697ec046edc037f61f0b46c267977bc7652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8dabfe3bf90c8e6a42be5f9076f73f8cc20132f2106824a703e97a1de544fa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3119ac0ebd2a8612a57eeff6eae0e9c7959d887a11eaed721104508bd8847ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db135684e92d31949effde7ee6ce4653e6b3d0f212873d07ab73212fcf5431a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4acae61f65ee85e81b3bafbcac49296367c02cc54e90cd9be439046e271606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2df18be01a30dca976f02748c93a8c6df63ab12bdb704eacaed31380fef2fb`.

Returns the packed walked flag. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `27290d96739510819c91af254f2148ef0ae45323fca66d4e954e2c2785051757``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

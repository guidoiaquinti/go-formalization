# Independent review of `net/netip.uint128.and`

**Verdict: FAITHFUL**

Evidence SHA-256: `6d03bde59b0d7bfa7e605c59469164dd0a002cfc5deb089fdae6c6870c5daab5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c0d28f3044b53c5e599a9f9afa2325f6b4fbd90c7f5869ec9f5d71cfb4aea97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb96dfbe686b63226bf5b82d82ca83f389c86f70b902af04f0e0f8651c5e81e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4966059c30ab508ac96634c0148df8c156742eb5b7d435ff06a2a054284955b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f3ff9b20fc07bfc72334092ceec51443af0ff9e1a457a1fbba111200cc14b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5827e358e830961917b9f1e97d88804a0cae5bb0e1c6d3e9d7b490135e1f6358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d917a7b12e6a710375a1381a54cf6381596ec40d261d46a392ad4931f4a9be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154a5023858f4ce3f2b6d8fb960725f0d9ebeefc92a383694ac27fe188374f28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37eeb4ed02cfdbaa8aab3553956ebae5a98127cbcee26253f9d817cbf9021ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f976617c77b3131bdbca7c9efe717358bfbc908b5f69985f5734c0156b0c62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d320a0eb07b9ff1683ba7fba042dd24c12517e3663bfd15d2d81d81b682d21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55bc7a9c95530e92b7307199af6c632a9e369820857180156ac6d0ced288b1ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1a35ebc990d2dbe7cadc5090f64610724d68a4601d9c13c1d87ab00d458cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c290f7e7d051a55700e7c0ea1d367e589d908bfb80e2f68e8d352808420c37bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58218f997a747b91c7be057dd66e3d8457a7a628be5ac15e51df9e056cf15a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fd78f31e921ea22a001c88b0f2bd071ffc64149c563f4adeecd33150d19114f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc767530798b65cd95ab96b8ff66b6494720663e76f9844d2350b222a97298d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cfd968d7ef731816fb59a8cce4b0d28f3941f4fb935500c5610857cd6529291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067fee32804f0f3f9110bd12605758ac1015475393b2aa071bff8df1573808da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1dea61e03b97ae775dd6c989998e59a2e253e64b574b0f347b4c9f95b1445cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10156a6722a0a1b75108230b96ab480a2d2683bfeba65c19f35d568a1cd75a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd0f453d5a35c26df9eb866d95d4f9b9498475628c2ffd3897a93558f651209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d9fe0266c30aa1ba6b28d9adba726c707d9fe7423de3e3d4bbf17cf7da51a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661cc570f7b7b14710864b5a930cc521c568d4691ac6308effed913f0dc96ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `754999c4b6de01600c8d7d6f4e6aac989e75cc36d75da326e5abcfd066cd2301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f76b6ca855ffa2701810c7220dd5b752acb0fc3b60188211b246827f583ea85`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. AND is applied to corresponding limbs. Distinct operand limbs reject accidentally exchanging the second operand’s low and high words.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source and Lean apply AND to corresponding limbs. Exchanging the second operand limbs failed the control. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `ed368211e919a86dd0d48ec6381deb59870894a7e0784c030242f5df0254ba3e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `time.Time.Clock`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `bf55d77ed54957e9455631b873c405c9a868a7f04f5e96630f049003446544a5`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `496a74bfb32056f46c2e1f3995d7d31847714a7748856596c628aa8308e42aa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26dbbb0891220f61100226790483c614d7033a8c74dea0f86fdd7c02389fff41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `200145b7f65162b9f230c7df5fd7e9382ded9e9f1549ddbd6c03fee12e929919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab591af0fe73fe206b24c32570d21de48d107cec7157e09b8cd5330fe69a86e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba65e77f9b30aa558f007da5e6435813f4a678e18e99a247faba8dc746e1b165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64829571237bd92cfa4c04187f7d679d4a98687ee42c2880f1a4cbdba006c407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c6659da390592cc69580324ff58901dcc8466a4ea99702c1ab08b30eaf4c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `607956ae52474db86e84fd22547d55c48a4eaafc61580cc6d2b00e8b5e79f08a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f777299bb5b9480c6e0456d56dc23e704ce289d8c839f17f16c17c635a8dac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c997ef002625105ca1a1e2e8dd2c8c1db110c8696c6deedda8149ea1b01f4c21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87e8321d8645386deef91ac615c98a2d7b2ba547220af96fc55c48db3d47c92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcf232aea0dd318c365651f14d0dc474b68ceaab6fba2037f9f8ed4a86093ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `869de2ec31ebe2c71c5ffbdb5bd6ee7774b4d142a616d18bf171a16e9ce246c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be6e208ef645484fd9e0eaa485c64376af734527e907100ab73074a92d174e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edb58786a2226dfdbb098903a69b9508c96b00457ca68f2dd053da5f5dd25bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd82b25153cfaa27cda17d15bf74cd0c1c2cfb9b132580c472ad14330c719439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4baffa85fa4265fee983a1bfc7755ec0545856bd6ada24f37316e58882861f57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47e9c49f70c4a17ac0bdffc82c11d19d03d1f8cf24dbe6f6d617155842a19581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5ad9a8735beca76b21fce521acbeefee431c57585513f62039a5af4f4da450f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19138a66df4613b642f53b971cd37d49b09faf62516f8cf99bf50e611a7c94e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `975ae799bc840be8d637e422ad2be446b00d25af8d13635d663571fc8fda50dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `710f61b435f72df648815af9403c735d0d7ae30cf5257059d3301bad275568a7`.

Returns the local hour, minute and second as a tuple. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `0685c878e9b10b4e8aed01da8af96e66027134e867e9a49015bea359daef769b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reduces local absolute seconds to a clock tuple. Literal controls check offset-adjusted hour, minute and second values. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `df9ce299bb7fe6bd44e114191f80191caf4cd4174478c891bd00e380855bac1f`.

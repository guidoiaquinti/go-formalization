# Independent review of `go/types.Const.Val`

**Verdict: FAITHFUL**

Evidence SHA-256: `48a2f841f35f8f4cf37f0ccc3663c8c2134a73f731ece60d73bc358fc283dff3`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `4ed30e6797e819f14a64f3cf38abdf832833df70aa4dcd2829ed54651f573cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e05a3f0c5a7b3e01780829705153d3af52a2d24ec5c5994e1869e897e4eebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3fe842f64c29fcbd8b4886aad990569c7add57e915476df3d9f000236330af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a193d6bc09808438d2b9842871c16bc93069304ab36765caed1f4b8c29dcae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97821e142896c65e07d1550dbe62d8d2ec10911c8b1fde2ad301e495da5042c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ced22da44842d2980e1e740f4da39815e76a4d0c715554cdacde131d7f40764a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9522c999b0fd163c6377b9ac58930a2f04fc8046bdb5615c5c84a5294eeeb713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `394d20813be3010f53d265e58f1e314c4d756a6dddfe7fef0e0d7cea9a67f1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe602d1ed8b025468302d063084c3088107e2be4fca1cbe1c5c29ee3976f8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6cf6cf7c29640267d627b0892f8824e8bec27620b4b30f8d797fa43f75591cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94a3750b366411715dde85163112bb4d559127f2cfbd20e6d9db584b936833a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de0b4443d49bed02a0fdd07225caec923ed46ffdae37b855422387be578dfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399d900ec7c512796081672a1bc4531bc543b0030ec70db1d32f3b26ebb17135`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a1e322a9e09fa016d9c7ef0692883b46a6aa43edc9351398014d23a4d87f6b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce727161dca14e3708399ea1a5825f366f48bc4b576268144fee5a24809de2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c831a5b9d214e0f39d80662c263425bf681efadbed4c300f21913d876f0df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eca4bed359c7c6d3fc8b092b64158d7a851b837e6e2d32f8a6dde3e41adafc3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6caf1fcc5b58eb90ad215932489aa328615c614f33da56f79c345e497242eae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e01e91ef3677556f0667c037bd9f5e14ef6c72adafee8b7830be37910896fddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f5cd03e296742e8b7a388f72cd08b45a8f6952ace86e6fc334609d6c97df19c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc38453191f26f422313fd85aecd360dd097e3e55c7f4582344f501f8edcaa78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd97950e50d8f1759846a4eaa5db4effc1abaddb8343589e36cf0f138ebf30fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f5bf2004ee5f79e989e7b81b5fdf05ad78f75c33cc965c83df5d90bb2b901e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92d045eb7526b8f2cf2db53ffe8d5bb606c4775b22aa4fbeecc0983a154ff28c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76a2aa9c73355f19d88a7d663d0156cee58253caf57c3756dd25a4dd2d420f2`.

The accessor returns the stored interface exactly and faults on a nil receiver. A typed-nil value and a nonnil constant separate retrieval from a nil default.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 4 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.

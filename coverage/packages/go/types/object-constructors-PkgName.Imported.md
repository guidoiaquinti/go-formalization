# Independent review of `go/types.PkgName.Imported`

**Verdict: FAITHFUL**

Evidence SHA-256: `fe97911261c471ea65d2b5c760c5d6af35980ee648d5d9601be2f05ff43c8c2a`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `8cb2f79e30d77eeba12991a259fb1a8ecdf91a9bcc8cb2f5faf9e43ba0f7e5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d0d44f9f7600ea9e1742d49607f6106c863960a579492f6244ac2cbd2c41f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1a5e7b381d5550ce84b49ff9db3a1a1a7a8f2a380627845137f1865e1ad2b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0920511e8124b03f4926f650ee8b2ade7ead8c1ba07d005f4a0b25e93c9563f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b7b2015e90d12b177d708e81d3eb6b724a2ea60dbc914b1a7383151bb8965ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9165c8963cc65b0b9284099b57d7e9db1c549bdbba0611b625fec275c410100`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c191e4fc3b1967eeeeb123f96632538e2bc80fd84bf03d94807f799ab75eed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d52a2bb1c34c9fd339df9d2a8d55ad5202982e7244dff8d515988c980f484f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2604495c3a721ecf20d38188e4cedeecfed271cb86ca04130095e14500630383`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb17cd8cd31e8cb53371978ea22c1663eb812249890c30e679b73d3c21b5806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e89562ee68d771caa00ddc8114e6591ec51a589a8c52bf1434e3dc778773f06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fff93495d1533cb8cab001a4a93643da953b41055af87b518f4fe2f7f5eecf6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f49c15e8462c42f030df4c6ac7e9052462120b2170aebbaa1ce4cd6ea419a45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37118f5010a4a5b72c0e87c26a96391c70f4567433821ca18932fa327f785a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5e0c525e941996bf3706eddfabed923e1b9d24591ba83c15673010c93d09ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6919b67771c5b92f35b2b220666334729424cf0c91940a929da7eab9434f2886`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e021607bd3d31764d3641f2bc13d7ee64d86956e1d6056115e0a5d44f049fa47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457a4abe48f85293418946d072a622ef051ad0e24533816f668f39e5328de3c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd1df8fbc65fba2a883268812cb22a854ad73c32fca81aa86edc03816a13bde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4a49cbe5adfbf85f823304d05965272a2cb23761ba391d20ede5070562cc35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff6afb1c93f3d777e6f304dd859ad15d15c650c7c34bc9f30cb345f491607f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `916ac8a62e547def0d7879fe7b00a9eb440a635beb40648ce4dcdf6691cd1e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a570072206eba0bce519c3073f844c9e8346f38b7a416b029e6ac2b663c48e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02ea345f3b57ffe0c333488c9ab43ace88c8821d4afad154c9a483adf5c9536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d25903e9c21699d8c0d3ea4936bbdbd8ae4019c6740356d74062bc4120dda62e`.

The accessor returns the stored imported package pointer and faults on a nil receiver. Fixtures with distinct owner and import pointers verify identity.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 6 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.

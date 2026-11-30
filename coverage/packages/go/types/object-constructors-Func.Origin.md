# Independent review of `go/types.Func.Origin`

**Verdict: FAITHFUL**

Evidence SHA-256: `6c7ea37185ba8aa84641899390b69768257a0314c302d655efd1f1bd447f02e3`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `ae76db83f6f80efec4c1a106820f48c503d5471b5c6d32e148ef48801e7587f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a1f930874901ddc164a9d43e621190e7fd6a823946cad445eb1d40cb847c40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `684353778cf1bf14d345628342cb9504cff825ea36983924ed308ab3624049ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f53e61ba407565d1b93cff730ac846e4ad776088c306f9133ecedce1ee21c142`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9937b73f3f5af581f53c59b0cf2eae65a9f9b9ee8a5b852ddbc3accf867feeea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b462d3c74c90a3c2cbf924bc8277a0c0c9864620cfae788a4f495b72d1f8ce37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a50e5707aee987f7bbe325f0ef314f423d0c7cace3c187556fc788f8cc67863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `134707f60a39f433cd8951a599578af1d7158b678ee06b8ecd37b49abb90b09a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4163befcef2afcb63774c426c3997ad4e53bbc96c70f9a02669087fa895aca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `732e513a4276f2ac01de7cf5c9fa1593bdf37402cb99a07158809e31391181c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb52f8f747ce9373b68f0f75f0281e9bc6e2a8c6cf67d3c5ea5a43b5dba5f83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01175213ad126b8177ee0a9d695fcdf7470f0968d3d3169805ae603f572fd7d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5d70e542785eb440ab3e974b3c2732283b5fc85e10946d5453db0d98b29d373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b24a6683a1ff9ab34e05d32e7e758a1653f246396cb09396d91960e41dfd5aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49a964e9190136e2380776faf6873cd7dbffaf7f259a17d42e57a89400e910f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fdf780211db9799698fc59a41288860cdb393332f639c82c0bd80f90ca71cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2da1a42fafafb4a89a689f711681318029de98e4be9cb02c33d7d71dfcdae52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aaafe44ffa0f0c5af931609eedea3d70a1d7e741f178ee9610f85631499814d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb491080eb9e90b768bd49432cb99a638a24a5ca66deb4c4415b27c659e9cc80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29fff086fa1876c42ed1ce9350447d78464a4b2f29bd9da96e8754692e6906dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42fc78f42c0618c5871d91f1cc739c6e6dd2049d73c28e34f698189a6eb5f9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `980e7bd0235197a774f58e80ee91827932fb52e42d0177662ac3cb42b4d01b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502e21e849b3e6bb2b17bae3a1e7195b1516b21155227ce101a955e06df67ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65aa78d699267d896bdd4e828d24f634375472b776f28a636abfbb73018e95ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ef21767d80806cfe258124994fe25324e8fcba12eee260dda711d1ff3d13f04`.

A set origin takes precedence over the receiver; absent origin returns self and nil receiver panics.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 3 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.

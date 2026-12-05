# Independent review of `internal/bytealg.IndexString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Index.lean) · [Comparison](../../../../difftest/internal/bytealg/index/check.go)

Evidence SHA-256: `5cc6c7de7e5b8fce4aaccf13c88fb877cba1da5132125f6b548f92e1e8720253`

## Independent review, 2026-11-28

The arm64 string entry checks raw bytes at increasing legal start offsets, with separate loads for needle-width classes. The Lean first-match theorem covers the abstract scan, with the native width restrictions enforced by the driver. The check covers 7,936 arm64 boundaries and 60,000 samples, exercising early, late, repeated and absent windows. The controls detect reverse search, a missed final window, and stepping beyond the window on two, three, and two fixtures respectively.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `aeb0aaac73fc0889020fae04e39f8a2b2d4461061b96a9b36d41ffee108cb959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1aa5f6f4bf0dc9028523afa7eb6c8c932aefccd6c12234630fc59b4d6d9bd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9a50fa378b98c9aa2a5070510ab0f8497fce99b1d448f11f2e87c78d3c5e6be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46da88da1c1420b14221a546dc4524f1b8a37dea27ab8dc29323c330c24b24d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408344b6765bca29e6f3c7479f68ac5dfa520780254654af43a40aee7ed0d28c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e5e6db241593a4955ca8c5be26e664edd6e56f7b3a3a84c416c6ddaf66b56f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11344ee53a3cea25264477a7409da619c55582674cc2584359093e889a51ea1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea2b0fc0dc26b42d908346e257159d0965a84f21636baa0f556689969f6edda6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0182147fa3acad354b4d8e30536fe61b3340e725625faf8397cbacf5aea35a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d946138431f4d229a5c314f7af0df29dc50b52da5f58e72b04289676bf2840`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38aba8b53368423683a24e886c596bd7f0aee7b7e07c5858c2585f3ebf88137f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602c4bb4ed3e169f8405cbbd9b7055168a2d0065be35a667c31bef887a941742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5fcb5357b2febc61304649bf5ead0c3c35a265dc6331f2786706c088461c73f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a44872f117f1928514f8df177817f5379e64a0960c9efd59e05c60385a6492de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6044121c0435f09d9c872da148b57e5387565251024da7c732783f3ff237b32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d60fa89f6c190efc01355bbaeffa7e5e52bb861237b010526a2082f488facb5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4625bcb69f1456e9cc1128e5d157098fc7de05ea1acda41455c19cd7f49cf087`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154e1563748a683d3b18873648e04bf2ec7afd618ff016d8456041caa72f86c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01d395c1dfca9528e7017a807074b81c9885068ad9ebebc22fd54d623c97825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5895814b7bd28db1ab07bc64eefaa2da0a651024ca81e1df5139cc48771191f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c52abb5ebe8ac3f0639258e98ecfe4566a76ddcc1bd6b41875d5178a939c3c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aeb3c6d05bcaa8de182c1b730418ca92c7a4d498942e75b1e45671258fa4f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `810845c5585bd9348d10e6956f3939ad58b2373eb9ce0e6dd24c0d6c0034488e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf70e0ff645255b9c1fc3158ed1d903905ececf6d8d66d814cb6f020d0329609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4746bad8db34c5c9711072ffb0d05672a1de5025d85863491b283326c6079b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f54c0745a12d9ff8e2b54b32e6a79837436f5351d785b04f45adf0c2871570c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0427284046f43f3b3cc016c733b09371fc3fed89492beba358546accf31f0e6a`.

The comparison calls the pinned darwin/arm64 `IndexString` assembly entry through the same-package bridge, using legal small needles. The source constrains arm64 to widths 2 through 32, and the checker uses widths 2 through 31 on amd64, the minimum of its dispatched maxima. The model adapts the existing byte-window scanner and proves the first-match predicate. Returned offsets count bytes in the supplied string.

The author comparison checked 7,936 arm64 boundaries and 60,000 seeded samples using 17, 2718 and 65537. Eight independent literal controls passed the pinned native entry and Lean. They exercise overlapping matches, malformed and continuation bytes, final and equal-length matches at the maximum selected needle width, independently misaligned views, and matches beyond the end of the supplied view. Returning the last match, dropping the last visible haystack byte, or extending the bounds to include the appended sentinel match would fail two, three, and two cases, respectively.

Return semantics cover the stated caller-supported domain. Architecture-specific instruction layout, wider amd64 AVX2 widths, and native execution on other profiles remain outside this review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.

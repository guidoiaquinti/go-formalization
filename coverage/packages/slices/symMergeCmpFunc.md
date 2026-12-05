# Independent review of `slices.symMergeCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Evidence SHA-256: `9cbcca9e02ca88db7d6bd1c7de0d7f9cffe546185bb54bdd7a0a3fe0f7665afd`

## Independent review, 2026-11-28

The source uses different binary search tie conditions at the two singleton ends. The tagged control distinguishes losing stable tie order and rolling back writes on panic. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e4ddc050d6e8216c4858f6f8505612c1298f6d8507fb79dda72616350f327b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `519af7b99f416232d6a27005a4347c8ecb81a1830dda64008bafc0546d19508b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cec47c37e829e15b992ea2304e6aee11b5e98bcdd78e1ebd22c68f7d046979e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88e3cbf26d34093f169e653307e5feaf0036177d2a82ff0c3ad3f45f5403456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `980f7f8d942324871b1c94ce102ee3310d6bcf2dd39318861c8a9a3d5a9da448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871c6585449b855d44e6e37e8046c6435c7802de267fc97e91f6a759894e8a34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08b11b99e4f519a3b658309a7048e61056c7a9eeadf4feb1c4bfc5c5b97d00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2d10d7cc1e471f6a27b368bd551f86dff8f93e26789504b964c979a71fb7cc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07a564cdf1ed2e29fd2fa41928730b2f7b721c3d0c6387c1acceaab55fc5b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f4e5ac1ced86b72fe43bea30dc10197393d0dbc4da784ecb947593d3b2f263c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81b799a9b172c07224f71685f2ebf2db660804781ce66f0c5c7897df893fa4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c97a7b458a2e89df9ac10fa76a557a2bb677edf32676c568b9bae0e803a8666`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5dcb6ffb967af118c23dc0e159e74e488b19f151c02b7e9a3081c360513a717`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e3bf766ea286ae0d745b2773f50243ff40ed4f99338d717fd39d9ba1aab79d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9449834a7de912ed77bc9d30199a07e4271fd3fe480f84a8180f64445c133132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c091bd1865ea5ea622b2eff7faabf7a5c1db9090c8dd7f47fdb2f750a1c7fa95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc290ca13b1e46e2a86778a68aabd8061b0b11a7bacccdf1900043a36ab526f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de706b83c863d32cc2907cbe72f9466bc315a8b0d82e0ea89d03126ab142e8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec8ecdeb25f534a450b9a26af5e585fb18f2330e340d796094227e289118bf1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d51e35404beb6e39ad7889fcfd09ec017ce8d3b88f2d09af3b5b6a1d52f4b7d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73471088201f5ac4e40e328248723dadd1406d40e41cbcc51cbb83321f15bb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f9b740125bba91011835ad8bc32b26ab5a8ad03432381bd40226933bb5890ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f6272fe4f1e56c47ea6b21f522d7dc89e35e5aaae92762219cf79c7935b2679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c29396556f72892f4fee49947878168a9d7b5a4522fa2255d7e615e19b177ea5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89d700aaf0f0fb72e108ed84d679d0214f2184a8422209814eab40d24466f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b45aa3f6f12c02648799c10b5d77078035d307a0dcc7317974fc42f252df3a`.

The comparator helper retained the relative order of equal-key tagged elements. A panic during the first recursive merge preserved the prior central rotation and stopped the exact callback trace. All 71,666 author cases for this declaration matched pinned native Go and Lean, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/Stable.lean) · [Comparison](../../../difftest/slices/stable/check.go)

Six paired native and Lean controls rejected six altered outcomes for stability, prior mutations on panic and nil callback timing. The registered scope uses valid bounded ranges and signed values with comparison-invisible tags for stable identity tests. Arbitrary callback side effects are outside scope. [Reviewer control](../../../difftest/slices/stable/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

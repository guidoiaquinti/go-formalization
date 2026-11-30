# Independent review of `runtime.isPowerOfTwo`

**Verdict: FAITHFUL**

Evidence SHA-256: `5754ac57da475a2272a3be17dac8ff4affffd07570e3e2622a4a77b373b9a757`

The pinned predicate accepts words with at most one set bit, including zero. The fixed controls reject a nonzero precondition on both widths and check the top bit of a native word.

The control passed eight fixed Lean rows split across both widths and four pinned native 64-bit calls. The differential passed 60,528 Lean cases at width 32 and 60,912 at width 64. All 60,912 width-64 cases also passed native Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537.

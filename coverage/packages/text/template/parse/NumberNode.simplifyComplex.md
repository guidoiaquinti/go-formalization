# Independent review of `text/template/parse.NumberNode.simplifyComplex`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e4de280687f3ad2ebc2444cbd1eeaa1c5ca47723d240c311acc5fab9a7b7ce2`

The pinned source first checks whether the imaginary component compares equal to zero. Only then does it copy the real bits and update signed and unsigned flags independently. The general theorems characterize the nil branch, the nonreal branch and exact field updates for a zero imaginary component. Host integer casts are projected, with round-trip equality modeled and tested.

The scoped comparison passed 51,257 profiles on Go 1.27.0 darwin/arm64, with PCG seeds 17, 103 and 2027 on stream 0. Four independent controls cover negative integers, signed zero, nonreal values and NaN. Coupling integer flags fails the negative case, and clearing stale slots fails the nonreal case.

Run `make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NumberNode.simplifyComplex`.

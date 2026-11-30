# Independent review of `runtime.addrRanges.findAddrGreaterEqual`

**Verdict: FAITHFUL**

Evidence SHA-256: `e52580a2b8d0d1874179339b24e7d686dec1f3e1d0e91d9f56cc1cf99d0b441f`

The caller receives the original address when it is in a range and the next base for an address in a gap. The final limit gives zero and false. Empty lists trigger the pinned fatal bounds failure in a subprocess.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent native rows and twenty literal Lean rows (both arena offsets) rejected 120 altered field combinations. The amd64 offset has no native replay on this host.

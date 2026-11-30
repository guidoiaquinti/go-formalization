# Independent review of `runtime.float64frombits`

**Verdict: FAITHFUL**

Evidence SHA-256: `1d152e27fe4998b1fe5ae668c9915b4267cd8ec37f95b6eeef9a038fe27734df`

The input word is reinterpreted as binary64 storage. The signaling NaN fixture rejects substituting a canonical quiet NaN. The test observes raw storage after the call.

The targeted Go 1.27.0 darwin/arm64 and Lean replay compared 60,400 pairs of storage words per declaration using seeds 17, 2718 and 65537. Five fixed Go and Lean controls rejected six altered observations. Arithmetic and byte order are outside the claim.

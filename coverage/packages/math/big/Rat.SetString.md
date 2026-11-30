# Independent review of `math/big.Rat.SetString`

**Verdict: FAITHFUL**

Evidence SHA-256: `a7913cea481859690d80d6d7bf0ad99d8eaca23b162bf3a05363f81446999bc7`

Mixed octal, decimal, hexadecimal and binary literals reduce to an exact normalized ratio. A zero mantissa bypasses power caps after its signed exponent is parsed, while a lexically overflowing exponent still fails. Literal fixtures distinguish both scale limits, guaranteed input consumption and the returned receiver identity. Nil nonempty input panics before storage can be used; nil empty input returns failure. Failed nonnil receiver state is unspecified.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,180 rows, including 180 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Thirteen paired literal receipts rejected thirteen altered observations. Two additional pinned Go checks at the inclusive power caps compare exact big integers without formatting them.

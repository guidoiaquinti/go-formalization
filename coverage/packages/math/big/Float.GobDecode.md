# Independent review of `math/big.Float.GobDecode`

**Verdict: FAITHFUL**

Evidence SHA-256: `fc8f58fd9673f546dc587b0b59b0d59567ecf98ddc1b5a47aeafd589700119ab`

The decoder resets the receiver for empty input. A short finite encoding returns after decoding the header fields, before replacing the exponent, mantissa or previous precision and mode. A completed decode restores a nonzero receiver precision and mode, resets accuracy, and rounds when the decoded precision decreases. Literal cases distinguish even and odd halfway ties and verify that an invalid mode panics during inexact rounding.

The pinned Go and Lean comparison passed 61,648 cases on darwin/arm64, including 1,648 fixed cases and 60,000 samples at seeds 17, 2718 and 65537. Seven independent recipient-state and diagnostic cases rejected seven altered receipts. The model observes the mantissa value and limb count within bounded encodings.

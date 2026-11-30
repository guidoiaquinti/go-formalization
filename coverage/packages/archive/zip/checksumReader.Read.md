# Independent review of `archive/zip.checksumReader.Read`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b962f53738f94f46932b1038e90ccbe595ce839f4adc608c99d0a19f37c6b8b`

The pinned reader bypasses callbacks for a sticky error. A backend read hashes the reported prefix before the size check. An overrun and a short EOF both return before setting the sticky field. A regular backend error or final EOF becomes sticky. With no descriptor, header CRC zero skips the comparison. A successful descriptor still compares the digest against a zero CRC. An exhausted descriptor becomes an unexpected EOF. The model projects hash values and uses the existing descriptor model.

The pinned Go 1.27.0 darwin/arm64 and Lean comparison passed 69,072 paired rows, including 9,072 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Eight independent literal paired receipts rejected eight altered outcomes. The control covers count wrap, size-error retry, sticky error identity, callback counts and the descriptor CRC branches. Backend counts are in range and descriptor bytes come from a finite byte reader.

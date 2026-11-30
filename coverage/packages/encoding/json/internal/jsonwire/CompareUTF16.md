# Independent review of `encoding/json/internal/jsonwire.CompareUTF16`

**Verdict: FAITHFUL**

Evidence SHA-256: `a4db2ab2143fcc05caea714e87c65c0d6e0f564a94a907201aabf4569d8342c6`

The comparator orders astral runes by their UTF-16 high surrogate relative to BMP runes and uses the original byte to break invalid replacement-rune ties. Independent literals distinguish a later BMP rune, invalid byte pairs, and genuine encoded replacement characters.

Pinned Go 1.27.0 darwin/arm64 and Lean passed 4,232 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Ten independent literal controls rejected ten altered outcomes across the suite.

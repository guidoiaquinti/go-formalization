# Independent review of `archive/zip.readDirectoryEnd`

**Verdict: FAITHFUL**

Evidence SHA-256: `8c6fe4d5c701b60a88859553b516a7281415b94045bbdeff8d88d404d154174b`

The parser searches the short suffix, retries the larger suffix as needed, and accepts EOF when the read supplied usable bytes. A different read error propagates unchanged. ZIP64 locator and end records replace the classic fields when present. The resulting base is computed from the directory size and offset. A valid directory header at the original offset selects the zero-base compatibility path.

The pinned Go 1.27.0 darwin/arm64 replay and Lean matched 60,069 cases, including 69 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven independent controls rejected seven altered outcomes. The fixtures use independently generated ZIPs for exact comment bytes and both scan and base paths, alongside a constructed ZIP64 replacement and exact error identities. The model projects the directory-header compatibility probe.

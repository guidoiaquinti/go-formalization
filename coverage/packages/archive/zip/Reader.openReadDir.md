# Independent review of `archive/zip.Reader.openReadDir`

**Verdict: FAITHFUL**

Evidence SHA-256: `8dbe6d3708b24fa9154b9da740b19bde6640cbaed59ea8f7fab6f5a44dd1e684`

The returned view is the range of immediate children, using the parent comparison in the sorted index. The controls reject returning a deeper descendant and moving an empty range to position zero. Go checks capacity for every returned view and backing identity when nonempty.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 60,242 cases per declaration, including 242 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected eight altered observations. The index scope covers fresh sequential initialization.

# Independent review of `archive/zip.Reader.initFileList`

**Verdict: FAITHFUL**

Evidence SHA-256: `28bb2bb74c266adc7e382c4234427f7f41c8f84ea706cfa521d1872c24c51582`

The first archive entry owns a duplicate name and retains its original file identity. The controls check the duplicate flag on both a later duplicate and a file that conflicts with a synthesized parent. The tested index also rejects dropping an implicit directory.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 60,242 cases per declaration, including 242 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected eight altered observations. The index scope covers fresh sequential initialization.

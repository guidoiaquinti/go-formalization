# Independent review of `archive/zip.Writer.Close`

**Verdict: FAITHFUL**

Evidence SHA-256: `7f1b21fc009fa06b01ab84a6b8dbe8f5811d3b75922f68fd04f8ff6227db8905`

Pinned Go closes an active file before checking whether the outer writer was closed. A successful close clears the active file pointer. The writer sets its closed bit before serializing the directory. The exact offset sentinel emits the ZIP64 record, while the classic footer preserves count and size fields that still fit. A failing sink leaves its accepted byte prefix.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 62,048 cases, including 2,048 boundaries and 60,000 samples with seeds 17, 2718 and 65537. Seven independent literal controls rejected seven altered outcomes. A separate native round trip checked final compressed entry publication and exact payload bytes. The Lean model projects the previous-file close outcome and models directory and archive footer emission.

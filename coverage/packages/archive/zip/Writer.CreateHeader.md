# Independent review of `archive/zip.Writer.CreateHeader`

**Verdict: FAITHFUL**

Evidence SHA-256: `53a01d7bf9436513d9382ea7c6f7207f920bdc90af2b5c88dfe7fcef0c0bd403`

Pinned Go closes the previous file before checking duplicate ownership. Header fields and timestamps are updated before compressor construction. Directory creation selects Store and issues its empty write. A later local-header write error keeps the appended directory record. The 728 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 passed pinned Go and Lean on darwin/arm64. Eight independent literal receipts rejected eight altered outcomes. They distinguish prior-error precedence, UTF-8 flag changes, timestamp extra bytes and exact output order.

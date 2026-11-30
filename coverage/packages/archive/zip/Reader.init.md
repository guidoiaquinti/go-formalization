# Independent review of `archive/zip.Reader.init`

**Verdict: FAITHFUL**

Evidence SHA-256: `db42afc9334178f58ebe79f09d5e842fda3f00327184b09a4651872a7437c4ef`

The initialization publishes the source and archive metadata after finding the end record. It preserves parsed file entries on a count mismatch or strict path failure. A matching count can suppress a terminal short or format result. Embedded archives add the discovered base offset to file positions. A read error before the end record leaves the receiver uninitialized.

The pinned Go 1.27.0 darwin/arm64 and Lean replay passed 61,344 cases, including 1,344 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven independent fixtures constructed with archive/zip rejected seven altered outcomes. They check prefix rebasing, exact path error and retained objects, count mismatch with a complete terminal header, tolerant matching-count short read and source error identity. Direct native checks also verify that each published file refers to the original Reader and ReaderAt.

The aggregate Lean build required the distinct result type name `ReaderInitResult` because the constructor model already declares `InitReceipt`. The rename preserves the fields, decisions and executable receipt.

# Independent review of `archive/zip.Writer.AddFS`

**Verdict: FAITHFUL**

Evidence SHA-256: `77f6898eafdf45e644c251cb517d79cbd7994d1b82569cc31a6d246c1af04c86`

The walk checks callback errors before skipping the root. A directory is added as a stored header and is not opened. Regular files use Deflate. A source that opens is closed even when copying fails, while a failed open creates no close call. The walk propagates its first failure and ignores source-close errors.

All 240 finite Go 1.27.0 darwin/arm64 and Lean cases passed. Nine independent literal receipts rejected nine altered outcomes. A separate native ZIP round trip verified ordered named directories, an empty directory, mode bits, methods and exact binary payload. The model uses a projected walk order and delegated outcomes.

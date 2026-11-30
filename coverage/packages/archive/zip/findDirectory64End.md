# Independent review of `archive/zip.findDirectory64End`

**Verdict: FAITHFUL**

Evidence SHA-256: `4ecf887cb8f7566d7a30cb1fa30df5fe217f449378178e59b1ac1ba5baa30383`

The wrapped signed subtraction determines the 20-byte ReaderAt offset. Controls distinguish a negative skip, a wrapped positive location, a signed locator destination, and rejection of a multi-disk record. The scripted return count alone does not determine success and the supplied read error is returned by identity.

The pinned Go 1.27.0 darwin/arm64 and Lean replay passed 61,379 cases across the shared three-operation suite, including 1,379 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Ten fixed controls passed and rejected eight altered observations.

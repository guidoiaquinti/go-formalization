# Independent review of `archive/zip.toValidName`

**Verdict: FAITHFUL**

Evidence SHA-256: `8ccb39bbbf56fa32ec4deb4e2d842b5c213547bd62af2b92b03d840ebeffd441`

The pinned normalization replaces backslashes, cleans lexical slash-separated components, removes one leading slash and trims parent prefixes. A bare parent component remains. Controls distinguish preserving a backslash and erasing the bare parent marker.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 60,242 cases per declaration, including 242 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected eight altered observations. The index scope covers fresh sequential initialization.

# Independent review of `archive/zip.headerFileInfo.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `481ea4e5127eddec075da1377ef41dd4320aaaa868bd3b0c1177532577765559`

The pinned formatting path uses the basename, rendered mode, signed selected size, UTC modification clock and optional directory slash. The model projects the clock as civil fields. Literal fixtures distinguish the minimum signed wide size, legacy size fallback, opaque invalid UTF-8 and NUL basename bytes, the directory marker, leap day DOS fallback and UTC conversion.

The pinned Go and Lean comparison passed 60,900 cases on darwin/arm64, including 900 fixed cases and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal controls rejected five altered outputs.

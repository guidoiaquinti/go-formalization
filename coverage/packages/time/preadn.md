# Independent review of `time.preadn`

**Verdict: FAITHFUL**

Evidence SHA-256: `16f6233034a0a75a5ff433e27f23ce6093aa8608143fd576dc9857e9d558e9f4`

The negative offset is relative to end, allowing a populated prefix before a short-read error. Controls distinguish seeking from the wrong origin, silently accepting a partial read, and skipping the seek on an empty buffer. The native replay checks copied data, untouched suffix and exact error branches.

The pinned Go 1.27.0 darwin/arm64 and Lean replay matched 61,363 shared cases, including 1,363 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Seven fixed controls rejected ten altered observations. The scope uses serial isolated regular files.

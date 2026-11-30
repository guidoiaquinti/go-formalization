# Independent review of `math/big.rsh`

**Verdict: FAITHFUL**

Pinned Go computes quotient digits by shifting the current word and propagating its residue. The Lean long division computes the same visible digits by dividing each column and extends the quotient with zero inputs until the residue vanishes. For a power-of-two divisor this needs at most one extra decimal place per shift bit. The control checks stale exponent preservation for an empty mantissa, exponent decrement at the first nonzero digit, exact quotient trimming, and identity at shift zero.

Pinned Go 1.27.0 and compiled Lean passed 65,544 rows on darwin/arm64, including 5,544 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control passed five literal rows and rejected eight altered field expectations. The scoped kernel audit passed all four registered properties. The claim concerns normalized visible digits and exponent within the registered magnitude and shift bounds. [Independent control](../../../../difftest/math/big/decimal-convert/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-convert/review`.

Evidence SHA-256: `db064378cf95642ebdc3eb0618a04ea08f1616a5694d6b71e34cff44f13a5fce`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5a155f9832b1f165aebd4c9413342d93e2f74d84d92c6f5a2c7df2b43b7ae082`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2856634c23d08ec2b1f4a3445105c69d3c5d7fc7aa1fc56e3d350a1f6f14fb7e`.

I independently replayed 5,544 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `dce34cbf5ede747f05c3c0f5637a78bb38a2253ecd2032b8a94d6fae0ddbbafd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef599b8980b46907fd7f0dd11c9154126ca34fcc8812290359afab7c9215fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf50bab6f253b595365dcfb74f020f045e3228b367016e6976d8883dc2c4992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e2fa03d98a695866dca35c2f715cd908741a2ceb59f6f5b7bc68d84aef22735`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9de6fa80a2ede2e2df0a3e5bcfd5f214205a1980b9503afe0ce3ba53483038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f12204f4538c0f82986e604ab24e9c4e610ff6cc72457919e3cd9f662c943cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4612da8750a5b9174df432d949c0ec31f8aae15bd59eaad9b264ea27d9374790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da52e04a08947fa76eb4a34bf99e0913fcdabe809be7339ac8ef71f1f4f514d`.

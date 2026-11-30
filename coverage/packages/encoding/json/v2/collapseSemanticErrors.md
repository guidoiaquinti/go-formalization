# Independent review of `encoding/json/v2.collapseSemanticErrors`

**Verdict: FAITHFUL**

The controls check that the inner as well as outer position is updated, signed offset addition wraps, and either intervening wrapper preserves original metadata. Native verifies the original interface and inner value identities.

Pinned Go 1.27.0 and compiled Lean agreed on 1,200 boundary rows and 60,000 sampled rows on darwin/arm64 at seeds 17, 2718 and 65537. Seven literal controls passed and rejected seven altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../../../difftest/encoding/json/v2/error-structures/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/v2/error-structures/review`.

Evidence SHA-256: `cc1d6effdbef57b4e463bf472865ccf933856ea480234e1f2fd891dee9be072e`

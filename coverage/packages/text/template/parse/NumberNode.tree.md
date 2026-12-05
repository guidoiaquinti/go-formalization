# Independent review of `text/template/parse.NumberNode.tree`

**Verdict: FAITHFUL**

Evidence SHA-256: `12ecc0e42f617370863f8df541140ea75703c184bd10007a0245d53405568f7d`

Pinned Go copies the full struct into fresh storage for Copy and returns the stored tree pointer for tree. The Lean proofs preserve the projected fields and tree identity, including nil behavior. The native comparison observed fresh copy identity, raw spelling and IEEE bits over 51,384 profiles for each method. It included 384 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0).

The native control rejected a copy that canonicalized the stored tag and a tree accessor that returned an equal-looking tree at a distinct address. Numeric parsing and allocation internals are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/NumberCopy.lean) · [Comparison](../../../../../difftest/text/template/parse/number-copy/check.go) · [Control](../../../../../difftest/text/template/parse/number-copy/review/main.go)

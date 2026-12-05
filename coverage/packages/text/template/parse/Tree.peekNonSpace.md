# Independent review of `text/template/parse.Tree.peekNonSpace`

**Verdict: FAITHFUL**

Evidence SHA-256: `95b4d8483b642aa55d985cd99791602fa145d8b5c085be868f3af19d79cc25c4`

Pinned Go loops until the token kind differs from itemSpace. A successful peek backs up once, and a panic interrupts the call before backup. The Lean proofs characterize these transitions over finite traces with enough fuel to reach a result. Lexer internals remain delegated.

The native comparison passed 51,160 profiles per declaration, including 160 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes a space token from a text token with identical bytes. It rejects failing to skip the space or failing to restore the text token on peek and checks that a failed fetch leaves no restored token.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeNonSpace.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-nonspace/check.go) · [Control](../../../../../difftest/text/template/parse/tree-nonspace/review/main.go)

# Independent review of `text/template/parse.Tree.backup3`

**Verdict: FAITHFUL**

Evidence SHA-256: `9c1e4a9f78ac78ab1e3d02f080e15ca255803fcbd9c5e171352c34c3b3c6c7dc`

Pinned Go writes the arguments into their designated token slots and assigns the absolute lookahead count. The Lean theorems characterize each slot, nil receivers, and preserved parser state. The native comparison verifies token metadata and checks actual replay through next. Lexing after replay is outside scope.

The comparison passed 51,064 profiles per declaration, including 64 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control rejected incrementing the old count in backup2 or storing the backup3 arguments in call order.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TreeBackupTokens.lean) · [Comparison](../../../../../difftest/text/template/parse/tree-backup-tokens/check.go) · [Control](../../../../../difftest/text/template/parse/tree-backup-tokens/review/main.go)

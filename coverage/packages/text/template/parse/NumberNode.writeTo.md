# Independent review of `text/template/parse.NumberNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `38a63359445e282c65e2e34408315695cb7c6d45a7d749c882061cde29848fb6`

Pinned Go returns the raw Text field from String and appends it unchanged in writeTo. The Lean theorems cover those outputs and applicable nil cases for ordinary builders. The in-package fixture directly calls both methods and checks the raw content and retained builder prefix.

The comparison passed 51,024 profiles per method, including 24 fixed cases and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control checked +0007 and rejected numeric reformatting and clearing the seeded builder. Numeric parsing, copied builders, allocation failures and panic payloads are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/NumberRender.lean) · [Comparison](../../../../../difftest/text/template/parse/number-render/check.go) · [Control](../../../../../difftest/text/template/parse/number-render/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NumberNode.writeTo
```

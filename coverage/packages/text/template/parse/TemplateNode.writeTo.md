# Independent review of `text/template/parse.TemplateNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e98d33459b8ef87657429249dafbdbdb0c74ce4e1d2374a8a3b23179d43fe69`

Pinned Go renders the original delimiters, template keyword, quoted name and optional pipeline. The write theorem accounts for partial output before a delegated panic. The copy theorem preserves the metadata and tree pointer with the canonical tag and the delegated pipeline copy. The accessor theorem preserves the stored tree identity. Nested pipeline operations are delegated.

The native comparison passed 51,120 profiles per method, including 120 fixed and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes unquoted names, substituted tree pointers, shallow pipeline copying and writing the closing delimiter after a pipeline panic.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TemplateNode.lean) · [Comparison](../../../../../difftest/text/template/parse/template-node/check.go) · [Control](../../../../../difftest/text/template/parse/template-node/review/main.go)

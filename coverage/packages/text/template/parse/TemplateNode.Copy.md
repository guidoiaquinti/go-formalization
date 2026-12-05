# Independent review of `text/template/parse.TemplateNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `5fd3f829f761c190e1cb1c494fffecd93154f7db95a90261980cb13f8cdb4372`

Pinned Go renders the original delimiters, template keyword, quoted name and optional pipeline. The write theorem accounts for partial output before a delegated panic. The copy theorem preserves the metadata and tree pointer with the canonical tag and the delegated pipeline copy. The accessor theorem preserves the stored tree identity. Nested pipeline operations are delegated.

The native comparison passed 51,120 profiles per method, including 120 fixed and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes unquoted names, substituted tree pointers, shallow pipeline copying and writing the closing delimiter after a pipeline panic.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TemplateNode.lean) · [Comparison](../../../../../difftest/text/template/parse/template-node/check.go) · [Control](../../../../../difftest/text/template/parse/template-node/review/main.go)

# Independent review of `text/template/parse.TemplateNode.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `dd51b99dc99af3fb969ed98b8de11485ce1d9cf8051b029a2da2f2be15851b8b`

Pinned Go renders the original delimiters, template keyword, quoted name and optional pipeline. The write theorem accounts for partial output before a delegated panic. The copy theorem preserves the metadata and tree pointer with the canonical tag and the delegated pipeline copy. The accessor theorem preserves the stored tree identity. Nested pipeline operations are delegated.

The native comparison passed 51,120 profiles per method, including 120 fixed and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The reviewer control distinguishes unquoted names, substituted tree pointers, shallow pipeline copying and writing the closing delimiter after a pipeline panic.

[Model](../../../../../lean/GoLean/Text/Template/Parse/TemplateNode.lean) · [Comparison](../../../../../difftest/text/template/parse/template-node/check.go) · [Control](../../../../../difftest/text/template/parse/template-node/review/main.go)

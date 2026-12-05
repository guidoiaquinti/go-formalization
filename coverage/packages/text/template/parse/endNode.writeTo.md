# Independent review of `text/template/parse.endNode.writeTo`

**Verdict: FAITHFUL**

Evidence SHA-256: `cd767c8cfd7b43656f7367799c7871adb56764f30f37b1b6ec273fff69547334`

Appends the tree’s left delimiter, the literal end keyword and the right delimiter to existing builder contents. A nil receiver, tree or builder panics before any writes.

The independent native control rejected a mutant that reset the existing builder prefix. The shared fixture checks exact bytes and nil behavior.

Same-package Go 1.27.0 overlay on darwin/arm64. 51,048 profiles per declaration: 48 fixed nil, delimiter, malformed bytes and integer boundaries plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Models ordinary strings.Builder writes over raw bytes. Copied builders, allocator failures, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/EndNode.lean) · [Comparison](../../../../../difftest/text/template/parse/end-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/end-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=endNode.writeTo
```

# Independent review of `go/doc/comment.mdPrinter.rawText`

**Verdict: FAITHFUL**

Evidence SHA-256: `43f0f5cb19f4d5ff0ef990aedb71164f54d43386519e536eb437316925700c29`

Independent revalidation checked the link branch theorems against the pinned source. Ordinary links append the URL bytes unchanged, nonempty resolved document links escape parentheses, and empty resolved URLs omit delimiters. Nested body failure preserves prior writes. The shared differential passed 56,300 profiles and the registered native control on Go 1.27.0 darwin/arm64.

Appends the Markdown bytes of finite text nodes, escaping text markup and replacing LF with spaces. Ordinary links preserve their raw URL, and document links omit brackets for an empty resolved URL or escape its parentheses. The result preserves bytes and UnreadByte validity up to the first panic.

The independent control checked ordinary link wrappers and DocLink callback input. The comparison oracle was corrected to escape parentheses in resolved document URLs. Dropping the initial buffer prefix broke the proof. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Native pinned Go via same-package overlay and compiled Lean compared against an independent rendering oracle on 56,300 profiles per declaration. Includes all 256 leaf byte values, nested links, ordinary and callback URLs, empty writes, nils and prior reads, and 51,000 PCG profiles from seed pairs (17,0), (103,0), and (2027,0).

Models finite acyclic text with nonnil link pointers and ignored nil Text interfaces. The buffer projection covers unread bytes, nilness, and whether UnreadByte succeeds. Document URLs delegate to the pinned docLinkURL model. A callback is projected to a pure supplied result or panic, with output writes committed only up to the first panic. Callback effects and exact invocation trace, buffer allocation and typed nil link pointers are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/InlineRender.lean) · [Comparison](../../../../../difftest/go/doc/comment/inline-render/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=mdPrinter.rawText
```

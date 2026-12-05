# Independent review of `go/doc/comment.autoURL`

**Verdict: FAITHFUL**

Evidence SHA-256: `8844c7cf8fa7124da0342e9271dad99877be061c041ff5038a48279cee9c058e`

Independent revalidation checked the pinned source and the registered theorem scope. The differential passed 60,027 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0.

Recognizes the pinned documentation URL schemes and a nonempty host, then returns the longest accepted path prefix. Sentence punctuation may occur inside a path, while trailing punctuation and unmatched bracket groups remain outside the returned text.

Eleven native controls passed, including ordinary prose boundaries. Pinned-source mutations retaining a trailing period or stopping at an opening parenthesis were rejected. The longest endpoint theorem is relative to the modeled host; source inspection and native comparisons cover scheme and host recognition.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared with the same independent prefix-enumeration oracle. Twenty-seven fixed cases and 60,000 PCG profiles with seeds 17, 2718 and 65537, stream 0. Covers scheme boundaries, punctuation, bracket nesting, query and fragment text, and non-ASCII continuation.

Reuses the pinned scheme table and byte predicates. Lean characterizes the strictly ordered list of path endpoints by a full-prefix bracket check and non-punctuation final byte. The model describes documentation text segmentation, and the differential tests ordinary UTF-8 prose with ASCII URL text.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/AutoURL.lean) · [Comparison](../../../../../difftest/go/doc/comment/auto-url/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/auto-url/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=autoURL
```

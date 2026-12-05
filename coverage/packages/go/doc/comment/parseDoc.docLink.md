# Independent review of `go/doc/comment.parseDoc.docLink`

**Verdict: FAITHFUL**

Evidence SHA-256: `060b66a2f4de275585153d44982786aab09a17a0a25c9c8cd6d1f80c074f00c4`

Independent revalidation checked the pinned source and the registered theorem scope. The differential passed 60,024 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0.

Rejects disallowed adjacent runes before any lookup. Otherwise removes one leading star, resolves names from the right, and chooses the package route for a nonempty package name or the local symbol route otherwise. Preserves lookup success, rejection, panic and invocation arguments and returns a successful link with the resolved import path, receiver and name.

The independent native control checked boundary rejection without callbacks, local method lookup, exact single-star removal, and full-path lookup without a callback. An actual pinned Go mutation removing all leading stars failed on **T.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared with the same independent routing oracle. Twenty-four fixed cases and 60,000 PCG profiles with seeds 17, 2718 and 65537, stream 0. Covers Unicode neighbors, leading stars, bare/qualified names, package fallback and slash bypass, callback outcomes and nil parser or receiver.

Reuses the pinned UTF-8, punctuation, identifier splitting and package lookup models. Projects callbacks to a returned answer or panic and one observable invocation. Lean represents the successful link by its target fields; native checks nil failure and unset display text. Differential samples ordinary well-formed UTF-8 documentation strings. Pointer allocation, panic payloads and callback side effects beyond invocation are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/DocLink.lean) · [Comparison](../../../../../difftest/go/doc/comment/doc-link/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/doc-link/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.docLink
```

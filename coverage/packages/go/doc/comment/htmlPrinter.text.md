# Independent review of `go/doc/comment.htmlPrinter.text`

**Verdict: FAITHFUL**

Evidence SHA-256: `1946bc440f3902c523f7616940abe04b2a308e7edf6c9993bf049de278bcf472`

The pinned switch escapes plain and italic text, emits anchors for ordinary links even with an empty destination, and omits the anchor for unresolved documentation links. The independent control checks all of these, escaped destinations and labels, recursive text order, and preservation of the incoming buffer and tight flag.

The shared comparison passed 51,008 profiles for this declaration on Go 1.27.0 darwin/arm64, with PCG seeds 17, 103 and 2027 on stream 0. The independent control rejected three mutations across the two declarations. The model covers the block and inline forms and projected callback results recorded in the registry.

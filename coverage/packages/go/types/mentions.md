# Independent review of `go/types.mentions`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source recurses through explicit embeddings for a concrete interface and through term types for a union. It uses `Identical` on all other descriptors, including named and alias descriptors, and does not consult method lists or tilde flags. The model's mutual proof equates short-circuit search with membership in the independently collected leaf classes for arbitrary finite represented trees. Identity internals and malformed cyclic descriptors remain outside scope. [Model](../../../../lean/GoLean/Go/Types/Mentions.lean) · [Comparison](../../../../difftest/go/types/mentions/check.go)

All 340 Go and interpreted Lean cases and five independent model controls passed. Reversing leaf equality, skipping union traversal, and searching only the first child each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 2, 3 and 3. [Reviewer control](../../../../difftest/go/types/mentions/review/main.go)

Evidence SHA-256: `df0ac312265e099b6244017de241aefc4b1c6ff479177f377d8484bbbe77eee0`

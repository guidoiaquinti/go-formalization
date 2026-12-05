# Independent review of `text/template/parse.Tree.newBool`

**Verdict: FAITHFUL**

Evidence SHA-256: `67bb5d14cb852ea11f9e8a7cd931d8bf6b61f2f09a0f1e2101f5ca182aa3ffdd`

The pinned source allocates a node with the supplied receiver pointer, position and any payload, and the constructor-specific node tag. The Lean equations establish the exact fields and an identity newer than any prior live node in its allocation model. Native controls check repeated calls return distinct pointers, including calls with a nil tree receiver.

The comparison passed 51,294 profiles for this constructor on Go 1.27.0 darwin/arm64, with PCG seeds 17, 103 and 2027 on stream 0. The independent shared control rejects wrong tags, zeroed positions, dropped receiver pointers and reused nodes. It also checks payload loss for Boolean and line-bearing nodes.

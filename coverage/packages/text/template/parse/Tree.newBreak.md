# Independent review of `text/template/parse.Tree.newBreak`

**Verdict: FAITHFUL**

Evidence SHA-256: `77185bb11f4916469ced5bc123a8fe1aa12a4ee739254d2706bbf84aa7840b70`

The pinned source allocates a node with the supplied receiver pointer, position and any payload, and the constructor-specific node tag. The Lean equations establish the exact fields and an identity newer than any prior live node in its allocation model. Native controls check repeated calls return distinct pointers, including calls with a nil tree receiver.

The comparison passed 51,294 profiles for this constructor on Go 1.27.0 darwin/arm64, with PCG seeds 17, 103 and 2027 on stream 0. The independent shared control rejects wrong tags, zeroed positions, dropped receiver pointers and reused nodes. It also checks payload loss for Boolean and line-bearing nodes.

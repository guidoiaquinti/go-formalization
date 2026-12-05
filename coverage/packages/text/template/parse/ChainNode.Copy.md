# Independent review of `text/template/parse.ChainNode.Copy`

**Verdict: FAITHFUL**

Evidence SHA-256: `af1d9d5bb979a91d67a7451c9179821a730bef446484d0a8eb5b1379472a1f0a`

Returns a fresh ChainNode with canonical NodeChain tag and the same position, tree, and child interface. Returns a nonnil field slice with identical bytes in order, and separate storage for nonempty field lists. A nil receiver panics.

The independent native control checked nil receivers and three nonnil fixtures, including field-storage independence. It rejected reusing the source node tag or sharing the original field slice.

Same-package pinned Go comparison on darwin/arm64. 51,145 profiles per symbol: 145 fixed nil/metadata/identity/slice cases, plus 17,000 per PCG pair (17,0), (103,0), (2027,0).

Projects node, child and tree identities and observable field backing identity to tags. Go checks pointer identity, exact interface contents, nonnil empty slice, and a field write to the copy. Exact capacities, storage pointers for empty slices, allocation failure, concurrency and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ChainCopy.lean) · [Comparison](../../../../../difftest/text/template/parse/chain-copy/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/chain-copy/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ChainNode.Copy
```

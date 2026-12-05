# Independent review of `go/types.cloneVar`

**Verdict: FAITHFUL**

The pinned helper copies the `Var`, replaces its type, and stores the source's original declaration identity. The Lean equations cover nil input, an original declaration without stored origin, and a descriptor that already carries an origin. They preserve all projected metadata, retain the original declaration identity, and give the copy separate outer storage. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/subst.go#L375-L380) · [Lean model](../../../../lean/GoLean/Go/Types/CloneVar.lean)

All 134 differential profiles passed. The independent Go control checked a copied embedded field with a nil type replacement, a second copy with a nonnil replacement, and an actual nil-source panic. It verified that changing the second copy's outer fields leaves the earlier descriptors intact. The three Lean control rows passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The proofs and control rejected mutants that replaced the stored declaration origin with the immediate source identity or retained the old type instead of applying the replacement. [Go comparison](../../../../difftest/go/types/clone-var/check.go) · [Reviewer control](../../../../difftest/go/types/clone-var/review/main.go)

The scope includes storing a nil replacement type. Later use of that type and allocation details are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=cloneVar
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/clone-var/review
```

Evidence SHA-256: `a63c6c4beafac78bc067db880ace3ec29ee9f0a2f61407c155e32438214f1b59`

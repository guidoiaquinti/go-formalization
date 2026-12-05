# Independent review of `go/types.Checker.declareInSet`

**Verdict: FAITHFUL**

Evidence SHA-256: `b133b702d5986ec66b1847622fed30197145e62351f394d1c9dff8c1437c334c`

The pinned checker inserts a field by Go object identity and retains the original object when that key is already present. The duplicate diagnostic uses the attempted call position, and the alternate points to the original object only if it has a valid position. The model preserves these choices over unique incoming field identities, using package paths for local names and package-independent exported names. [Pinned declaration](https://github.com/golang/go/blob/go1.27.0/src/go/types/struct.go#L200-L209) · [Pinned set insertion](https://github.com/golang/go/blob/go1.27.0/src/go/types/objset.go#L21-L31) · [Lean model](../../../lean/GoLean/Go/Types/CheckerDeclareSet.lean)

The differential check directly called Go on 3,770 deterministic profiles. It compared acceptance, nil versus allocated map state, retained object IDs after every operation, and diagnostic roles and positions. The control checks seven independently stated outcomes, including consecutive duplicates, absent positions, and matching local spelling across different package paths. A rebuilt runner variant that replaced the first binding with each rejected object retained ID 2 and then ID 3, whereas the correct result kept ID 1. A second variant used the attempted object's position and reported offsets 27 and 34 instead of call-site offsets 111 and 122. The control rejected both variants. [Go fixture](../../../difftest/go/types/checker-declare-set/testdata/checker_declare_set_test.go) · [Reviewer control](../../../difftest/go/types/checker-declare-set/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies to ordinary nonblank field objects. Scope mutation and automatic field processing remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.declareInSet
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-declare-set/review
```

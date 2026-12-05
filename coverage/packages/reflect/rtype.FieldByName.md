# Independent review of `reflect.rtype.FieldByName`

**Verdict: FAITHFUL**

The pinned method validates the receiver kind, then returns the first
direct match if one exists. Otherwise it searches embedded structures
by increasing depth. Multiple matches at the first successful level
produce a miss, including the case where two paths reach the same
embedded type. Valid promoted results retain the leaf field's
metadata and offset relative to its immediate containing struct, with
the full index path supplied separately.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L788-L794) · [Embedded lookup](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1239-L1363) · [Lean model](../../../lean/GoLean/Reflect/TypeFieldByName.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed all 4,953
deterministic queries. The registered theorems characterize direct
matches and resolve the first embedded frontier when it contains a
match. They leave the continuation through an empty frontier
unconstrained. I changed the recursive continuation to return a miss
unconditionally. Lean still compiled every registered theorem. The
exact differential rejected case 97, where the mutated model returned
no field and pinned Go returned a promoted field with index path
`[1, 0, 1]`. A theorem for the first successful embedded depth after
arbitrary empty intermediate levels is still needed. The recorded
scope already excludes equivalence of the internal queue algorithms,
raw layout, and index slice backing identity.
[Comparison](../../../difftest/reflect/type-field-by-name/check.go)

The independent reviewer control uses eight literal outcomes and
checks the field descriptor, local offset, full path and kind
precedence. The pinned method had zero mismatches. Stopping after
one embedded level failed two fixtures. Omitting the path prefix
or accumulating parent offsets each failed three. Selecting one
embedded match after ambiguity and prioritizing an empty name over
the receiver kind each failed one.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.FieldByName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-field-by-name/control
```

[Runnable reviewer control](../../../difftest/reflect/type-field-by-name/control/main.go)

## Re-review of the revised search proof

The new induction over `MissPath` rejects the original mutation
inside `search`. The repaired baseline still passed all 4,953
exact profiles. However, the operational search and the theorem's
`MissPath` and `Terminal` hypotheses share `nextFrontier`. I added
`.filter (fun _ => false)` to its result. Every registered proof
compiled unchanged, including the new induction, and the differential
again rejected case 97 with the same missing promoted field. The
first terminating frontier theorem needs a complementary result
specifying which genuine embedded paths enter the next frontier
independently of that operational helper.

## Re-review of declared frontier expansion

The revised baseline passed all 4,953 queries. The independent
`declaredChildren` traversal now constrains the implementation's
frontier expansion. Forcing `nextFrontier` empty failed the new
`next_frontier_declared_edges` proof. Exact name matching remains
unconstrained for arbitrary queries. I changed the model to reject
query identity 4 in `nameMatches`. All registered proofs compiled
unchanged. The differential rejected case 39, where the mutated
model missed a field whose pinned path was `[0, 1]`. An independent
exact-name characterization must constrain the query predicate used
by both the direct and embedded searches.

## Re-review of exact query matching

The revised proof specifies ordered field candidates and exact name
equality without the implementation's matcher. The root and embedded
frontier proofs both use these declared matches. The prior mutation
rejecting query identity 4 now fails at `nameMatches_exact`. The
full terminal-frontier theorem uses declared edges and exact name
matches through arbitrary preceding empty levels. The revised exact
Go comparison passed all 4,953 queries and the eight-fixture
reviewer control passed again. The model still abstracts the runtime
queue structure and checks index paths by value.

Evidence SHA-256: `2069a79e968996eb8e84ac0a642d76f0a214a7bf0c059b5a08ea8aa22725d770`

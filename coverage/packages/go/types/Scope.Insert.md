# Independent review of `go/types.Scope.Insert`

**Verdict: FAITHFUL**

Reviewed author commit `a667191` against pinned Go 1.27.0. Returns the prior object for a duplicate name without changing either binding. Otherwise inserts the supplied object and adopts the destination as parent only when the object had no parent. The native overlay checks source positions, object and parent identity, iteration and binding effects in ordinary eager scopes. The corresponding theorem passed the scoped kernel audit.

Pinned Go and compiled Lean agree on 1,330 fixed and 60,000 sampled cases (seeds 17, 2718 and 65537) on darwin/arm64. Six independent literal fixtures reject eleven incorrect observations, including the Universe-parent case, position gaps and ends, early iteration stop, duplicate names and preservation of a preexisting parent. Lazy bindings, arbitrary index errors and concurrent mutation remain outside scope.

Run the [reviewer control](../../../../difftest/go/types/scope-meta/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/scope-meta/review`.
Evidence SHA-256: `f1093bc72d8eced1e1c342efc3bc0a74f2857c7d908d708709eb3d74042a559c`

## Independent review, 2026-11-28

Insert returns the previous object on duplicate keys, adopts a new object only when it lacks a parent, and retains preowned objects' parents. The pinned Go 1.27.0 overlay and compiled Lean agreed on 1,330 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The enhanced reviewer control passed six literal fixtures and rejected 16 wrong observations.

The preceding digest was `db7b05ef2add79ba0c6e467be0f422c9b368a577f6afb787e779068c67c6e5e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f22eb3bb61dc9685ada7bc8a30ad470263f535eea9243beedefaf91c6054c2e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b4ebe37f56d5a1180ae727870dce4d4b37c46f84fa5f6d235e65fff793bbae`.

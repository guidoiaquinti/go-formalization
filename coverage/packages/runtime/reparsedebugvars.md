# Independent review of `runtime.reparsedebugvars`

**Verdict: FAITHFUL**

Evidence SHA-256: `ca3be56bd09ddf991832c53c64cbfddd4b1b43b2ccfd2e14e4076f57991dc741`

The pinned source starts with a fresh seen set, applies the environment and link defaults in that order, and zeroes unseen atomic settings. The model invokes the same bounded parser projection twice and performs the reset. The three kernel-checked theorems cover an environment match, a fallback match, and an unseen setting. In particular, a malformed assignment is still seen by the pinned parser and can preserve the previous setting while preventing defaults from overriding it.

The exact selector passed all 22 shared rows on Go 1.27.0 for darwin/arm64, including ten setting pairs in each of two owned subprocesses. The reviewer control adds eight independent setting pairs with varying prior values. All eight real runtime calls and the reference outcomes passed. Default-first, leftmost-first, no-reset and ignore-malformed mutants failed four, three, two and two cases, respectively. The bridge restores both selected diagnostic values and the synthetic link default after each call; the fixture also checks the profiler-depth and safety-default invariants. The claim is limited to the two tested diagnostic settings and deterministic owned child processes.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=reparsedebugvars
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/runtime/env-reparse/review/main.go
```

[Model](../../../lean/GoLean/Runtime/EnvReparse.lean) · [Comparison](../../../difftest/runtime/env-reparse/check.go) · [Reviewer control](../../../difftest/runtime/env-reparse/review/main.go)

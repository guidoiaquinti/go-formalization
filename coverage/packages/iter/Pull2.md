# Independent review of `iter.Pull2`

**Verdict: FAITHFUL**

The pinned source starts the producer when next first switches to it. Each successful yield parks the producer, and the next call resumes it with true. Stop instead causes a parked yield to return false. A stop before the first next suppresses producer startup. After completion, next returns two typed zeros with a false validity indicator.

The registered transcript theorem covers every finite serial script on the modeled cooperative producer. The cursor specification indexes the original values and counts the next calls before the first stop. At each call boundary it determines the optional key-value pair, the remaining suffix, and the producer's start, resume, and completion observations. The cursor count is capped for resumes, so further next calls after exhaustion leave the state unchanged. The differential executable renders the proved transcript. Panic, Goexit, improper yield, racing callers, and runtime identity are outside scope. [Model](../../../lean/GoLean/Iter/Pull.lean)

On Go 1.27.0, darwin/arm64, the comparison passed all 60,768 scripts for this entry point. It exhausts the 128 seven-operation scripts for each of six sequence lengths and adds 20,000 sampled scripts per seed 17, 2718, and 65537. The reviewer control checks lazy startup, ordered values, the second resumption, stop completion, post-stop zeros, and an empty producer. A wrapper that returns before invoking the second next fails when the fixture expects (7, -3) and one successful resume. [Comparison](../../../difftest/iter/pull/check.go) · [Reviewer control](controls/Handoff/main.go)

```sh
make diff TARGET=iter PACKAGE=iter SYMBOL=Pull2
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/iter/controls/Handoff/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `952bc4a7267c222ca06fa774be94e9ad8ea86bca98fdbedcb5504d06df1823a2`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=iter`. The verdict applies to the recorded scope.

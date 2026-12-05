# Independent review of `path.getEsc`

**Verdict: FAITHFUL**

## Current revalidation

The model separates escape detection, rune decoding and the required nonempty remainder. The native control distinguishes a valid replacement rune from malformed UTF-8 and rejects exhausted tails. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `7a366b78cddefe98f9ec560bdc5f5790fc48e88126c5ec62e8a661ebdb6fa4f3`

Independent revalidation checked the exact operand, UTF-8 remainder and error against the pinned source. The shared differential replay passed 51,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 103 and 2027. The registered reviewer control passed and distinguished its mutant.

The proof separates empty and forbidden leading operands from decoding, removes one escape introducer when applicable, and specifies the decoded rune, remaining bytes, and exact error predicate. Twelve controls passed. Treating every replacement rune as invalid failed one fixture, and accepting exhausted tails failed two. [Model](../../../lean/GoLean/Path/Filepath/GetEsc.lean)

Go 1.27.0 darwin/arm64 and Lean agreed on 524 fixed and 51,000 sampled profiles using seeds 17, 103, and 2027. Go called the private declaration through a package overlay. The verdict covers the non-Windows path profile, with resource exhaustion and error allocation identity outside scope. [Comparison](../../../difftest/path/chunks/check.go) · [Reviewer control](../../../difftest/path/chunks/control/main.go)

Previous evidence digest `25ab8003222076f4a633454a742377dcb0bdd558de1c0242d76b3ec1b6472501`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

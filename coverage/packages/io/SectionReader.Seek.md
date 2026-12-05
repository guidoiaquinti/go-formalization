# Independent review of `io.SectionReader.Seek`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,800 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by using the section base for an end-relative seek.

The repaired `sectionReaderSeek_int64` theorem specifies the complete result for every origin and cursor, using Lean's signed Int64 interpretation for both the sum and the reported difference. It checks the below-base and invalid-origin failures and places no upper bound on successful offsets. The original SeekEnd-origin mutation now fails that theorem.

The independently registered control feeds four consecutive transitions to the compiled Lean driver. Go reports 12 after an end seek, then 13 after a current seek, rejects a seek below the base, and reports 13 again. The same replay checks absolute modeled cursors 17 and 18 and their retention on failure. A scratch model that preserves the end-seek return value but overwrites its cursor with the base fails this control. The original scoped comparison and the control passed together. [Reviewer control](../../../difftest/io/section-reader-position/review-seek/main.go)

## Previous HOLLOW verdict

The pinned method adds the signed delta to the selected base, current offset or limit, rejects results below the base, and otherwise updates the offset even beyond the limit. The registered theorems characterize successful start seeks and invalid origins. They leave the current and end transitions and the valid-origin failure paths unproved. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L524) · [Lean model](../../../lean/GoLean/IO/NewSectionReader.lean)

`make diff TARGET=io PACKAGE=io SYMBOL=SectionReader.Seek` matched 50,800 profiles on Go 1.27.0 and Lean 4.35.0, Darwin/arm64. The 400 boundary profiles and 16,800 per PCG pair (17,0), (103,0), and (2027,0) use constructor-reachable sections with an initial cursor at the base. The Go comparison also queries the cursor after each seek. The Lean driver checks the returned position and discards the absolute cursor in the successful model result. [Comparison](../../../difftest/io/section-reader-position/check.go)

Changing only the end origin to `seekFrom state.base` compiled the entire model, including its registered theorems. With base 5, size 10, and `Seek(2, io.SeekEnd)`, pinned Go returns 12 and the compiled mutant returns 2. `GOTOOLCHAIN=go1.27.0 go run ./difftest/io/section-reader-position/review-seek` passed against the original model and failed against this mutant. Its native checks also exercise a successive current seek from a noninitial cursor and verify that a below-base error leaves that cursor unchanged. [Reviewer control](../../../difftest/io/section-reader-position/review-seek/main.go)

Evidence SHA-256: `bff90f18c3b4e4ad0d72d9c289c116f5b27dca989a362b33ec8059b1576496e8`

# Independent review of `io.copyBuffer`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,406 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by discarding the accumulated byte count in the buffered loop.

The repaired `copyBufferCore_schedule` theorem classifies every buffered step and sums all successful steps before the first terminal classification, including that final count. The specification separately handles empty reads, invalid and short writer counts, writer failure identity and precedence, and final read EOF. The original mutations that discard earlier counts or give a simultaneous read error precedence now fail the step proof used by the schedule theorem. The registered comparison and buffered prefix/precedence control passed together on the repaired baseline, including 50,406 profiles for the exact private method.

The proof concerns the finite buffered transfer summary. Scratch identity, byte contents and callback counts are observed by native checks. [Comparison](../../../difftest/io/copy-buffer-core/check.go) · [Reviewer control](../../../difftest/io/copy-buffer-core/review/main.go)

## Previous HOLLOW verdict

The pinned buffered loop writes a positive read before processing its error, validates the write count, and gives a write error precedence over a simultaneous read error. The registered equations cover terminal EOF after a full write and a short write with no writer error. They do not constrain accumulation through earlier steps or the precedence of a nonnil writer error. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L407-L458)

Two independent mutations preserved all theorems. Dropping bytes written in earlier successful steps changed runner row `0 2 0 2 0 3 1 1 3 1 0 1 0` from `3 3` to `1 3`. Giving a simultaneous read error precedence changed it to `3 1`. The independent native control confirms three total written bytes and the original writer error after a full two-byte write followed by a read that returns data and EOF. It verifies scratch identity, payload order and exact callback counts.

The exact comparison passed 50,406 profiles on Go 1.27.0 darwin/arm64, including six deterministic boundaries and 16,800 per PCG seed pair (17, 0), (103, 0) and (2027, 0). The independent native and Lean controls passed on the original evidence.

[Model](../../../lean/GoLean/IO/Copy.lean) · [Comparison](../../../difftest/io/copy-buffer-core/check.go) · [Independent control](../../../difftest/io/copy-buffer-core/review/main.go)

Evidence SHA-256: `ee491ea19111e778cf92aa7220129e552570262d42f96274182211beb09195ac`

# Independent review of `io.teeReader.Read`

**Verdict: FAITHFUL**

The pinned [Go method](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L627-L637) passes the prefix of a positive read to the writer, including when the read returned an error. A write failure replaces the read count and error. The repaired proofs quantify over arbitrary writers and specify their exact count or post-read prefix, the zero-read branch, and both outcomes of a positive write. The compiled comparison now supplies a prefix-sensitive writer and varied bytes. Native fixtures verify ordering and buffer guards.

The exact comparison passed 50,415 profiles on Go 1.27.0 darwin/arm64, including 15 boundaries and PCG seed pairs (17, 0), (103, 0) and (2027, 0). The independent Go and Lean count-sensitive controls passed. A driver that substituted the empty prefix returned `0 4` instead of `2 3` on runner row `3 1 2 3 127`. Substituting an empty prefix on the model side of the prefix equation failed the proof as well.

The initial review was HOLLOW. Changing `write n` to `write 0` preserved every then-registered theorem because they supplied constant writers. For a three-byte read and a writer returning its observed prefix length with a distinct error, the mutant returned count 0 instead of 3. The arbitrary-writer theorem now rejects that mutation, and the repaired differential also rejects it on the runner row above.

[Model](../../../lean/GoLean/IO/TeeReader.lean) · [Comparison](../../../difftest/io/tee-reader-read/check.go) · [Independent control](../../../difftest/io/tee-reader-read/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,415 read/write profiles. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/TeeReader.lean) · [Comparison](../../../difftest/io/tee-reader-read/check.go)

Evidence SHA-256: `61cf0ca7401e0e4d93b5601776c7148781cad8524a1359c28332ae79380019e2`

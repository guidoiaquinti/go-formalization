# Independent review of `path.lazybuf.index`

**Verdict: FAITHFUL**

## Current revalidation

The proof indexes the selected backing rather than limiting access to the written prefix. The native control distinguishes both backing selection and the written-length alternative. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `1c4c6d364988b92319aed1d26130f07055e087fab10dc8cb66ee0772006bcb65`

Independent revalidation checked signed indexing into the selected backing against the pinned source. The shared differential replay passed 51,012 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 103 and 2027. The registered reviewer control passed and distinguished its mutant.

The proof checks signed bounds against the selected backing length, regardless of the written prefix. The controls reject reading from the source when materialized storage exists and checking bounds against the written length. [Model](../../../lean/GoLean/Path/Lazybuf.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 51,012 profiles, including 12 boundaries and 17,000 cases per seed 17, 103, and 2027. All four shared overlay control groups passed. The claim assumes a written length within the source length and equal source and storage lengths when storage exists. Allocation identity, panic text, and resource exhaustion are outside scope. [Comparison](../../../difftest/path/lazybuf/check.go) · [Reviewer control](../../../difftest/path/lazybuf/control/main.go)

Previous evidence digest `a3ea7bc9f919fd81dcc55b1a85bbad8556fccacdba230482eda273161ae0bc9b`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

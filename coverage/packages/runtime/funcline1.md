# Independent review of `runtime.funcline1`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source returns question mark and zero when function metadata is missing, either stream returns −1, or the file number reaches the filename-table byte length. Otherwise it returns the delegated filename and resolved line. The proof covers all projected branches, including preserving the line when the returned filename itself is a question mark. The native fixtures use linked source positions and exact in-package calls with the optional stream offsets present or cleared. Stream decoding and fatal lookup behavior are outside scope. [Model](../../../lean/GoLean/Runtime/FunctionLineLookup.lean) · [Comparison](../../../difftest/runtime/function-line-lookup/check.go)

All 26 pinned Go and interpreted Lean cases and six independent controls passed. Removing either missing-stream guard, using a strict instead of inclusive upper bound, and clearing the line whenever the delegated filename is a question mark each failed a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 2, 3, 4 and 6 respectively. The file-number bound and delegated question-mark witness were exercised in the model only. [Reviewer control](../../../difftest/runtime/function-line-lookup/review/main.go)

Evidence SHA-256: `a266e912d75ab9bd34f3b82026a44bfcdaf6c5aa9fbd35f1ad563a053120a16d`

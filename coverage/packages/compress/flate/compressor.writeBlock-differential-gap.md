# Differential mismatch for `compress/flate.compressor.writeBlock`

Go 1.27.0 on darwin/arm64 and compiled Lean disagreed on the shared block-writer fixture with operation 3, prior 1, pattern 0, size 8, seed field 68, flags 12, penalty 5 and sink 2. The wrapper agreed on block start 39 and nil error. Go closed the prior block and recorded nine tokens. Lean kept its previous-header state at 110 and recorded eight tokens. Both received the same block input. The discrepancy still needs to be attributed within the model or comparison.

Run `make diff TARGET=compress/flate` from the repository root. The driver prints the complete failing input and receipts. The mismatch was first observed in the full seeded run, after the reduced boundary run passed.

The pinned reuse check reads offset, length and literal histograms. Lean's block writer delegated to the existing reuse model with only offset and literal entries. The block writer now passes the 30 length slots as well. The original failing input is an explicit case in the differential driver.

After the correction, the compiled Lean receipt exactly matched the original Go receipt. A reduced replay of 10,717 observations passed on darwin/arm64, including the regression case. The full seeded replay is still required.

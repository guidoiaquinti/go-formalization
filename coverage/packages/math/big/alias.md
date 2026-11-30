# Independent review of `math/big.alias`

**Verdict: FAITHFUL**

The pinned helper compares each slice’s last capacity-addressable word after requiring positive capacity. Ordinary two-index views from the same backing array share that endpoint when both have positive capacity. The control includes two empty positive-capacity windows, an empty window at the array end with zero capacity, and equal-valued independent arrays.

Pinned Go 1.27.0 and compiled Lean passed all 8,121 finite fixture configurations on darwin/arm64. The independent control replayed seven literal fixtures and rejected eight altered observations. The native bridge also checks that both backing arrays are unchanged. The scoped kernel audit passed the registered properties. The claim covers valid two-index slices with stable backing capacity, including nil and empty slices. [Independent control](../../../../difftest/math/big/nat-window/review/main.go)

Run the control with `go run ./difftest/math/big/nat-window/review`.

Evidence SHA-256: `de265f23da756967a1a1619ef6d29bb13383dee53293ac83278ecbc846f0e5b0`

I independently replayed all 8,121 configurations in the finite slice-window pool in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `7fc456942cfda9e95e14881bbaff92deeaf7a0b6d606df19b6691dfe437f6d90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9719c253ee10fd6210e738cbece65882421615d183e3a25abfafcdce24ada9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fdc47f467fc086414e637972f86e80eb0029bc4043d7698d5b9976d553a1e35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee864d4a11e8f46ffcf1428d6665b5f5c79cff9f877ada2ab088c74eb5d58355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f5f10d345e3ebdd26a6271a208a9dc15baa4f8096f1ed6ec833901a2cb775c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8440dad9783115b4bbe10e186b6ad4de3dc501e909454f7bf63a3ec9dde46f18`.

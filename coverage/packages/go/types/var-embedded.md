# Independent review of `go/types.Var.Embedded`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Reads the embedded flag, independent of the raw kind. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected always returning false in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `6786fc2cb140e8ffc64693c4121ba4e3032c80d04b9a8138069020306bf9f0a0`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `e9ac6b729055594745e3337dc9add3955e737d43dabfff810feb9ddbad7d74dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2174f5d9bfc3c5ce67243aca7b4e7ef6f2739021b547743d0e81b6187d31a2d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7a496a175d169fb0d4060496a06c7816a74dcf8cfd13099f462970b325d31d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcf8e546661c32573eda8c9c0fc87bcad24e897d67c395b134467e9a717e6829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc40591acf9f575d74ac9a7595f033c6e99d3fd6f01156cc4ae32c77c19f8446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89039683279f958a040ae80a936d312868069064618f6e4633e5a95b042c1593`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98c5c0ac27152ede96fdfaacff6311fc6063cb99bff07b15ff5a839403cda4e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbdc7b26d78b08418576c290da7a550dad3709ab001653f4737dd6579b264d78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f342938392db4fb6ac505e701cc242bbcfdb0f496aab3b8cc75f87b256c070e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3dba3c9c307b1823bb2d8f2eb2abd715e8479144ceda1bf60ce8b53fbe24180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05eced4358f282d9ce83d3b7dd85640710f31fdfb47bcd57c1977bbcc826bdca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5edc69b85ed5c4f83b2370f9e990df9bc9f5ddcdebc100b039dd5b7c5aa8b4f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9a2613608d63e7232ef6ca28df44d800a5fb34387bf6ab32d5893b5a69636f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028a449acc42718fb73ca47b7ab918684aa28783dcbc002e1769b8584ec66240`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `466fc37e9f389e8adccab12d270ee8ea82961430ebddf98f49d258292eb67d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19fed66d6511e829caea70c8151a56b1976f15d13d05e189806e8369d4d18c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d5583483108296d8510bbcf64545c00538105d9825bb350070f497def215ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef02b418f2dfd031b2824dad408f76978c903212f0becbc39997a69f5600e08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d9c5343f8192aa4f24241ce0c47eb2a16c7aa4ad9420e939353d963020eceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e1551b968b7d35ea6861ec67c2c9f42d2db0d580514530c49400878efe0fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f0ba0546096ee6a1aa68359b6b386eb7e435f7a5dfe74c78415c4cfbf7b712c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd7e4fd4c2aba9115c5220037bb9edf7f26266cd9341863420a613604ade3a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51cfccebc94cc3e6a442229c8aa35b951df766426bdf4bcb635b2b1f90ff2670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8fa1fcf40e5135b5d73875ee929e57776856021bfab002be5be7c4bae877536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c722f00a4e034bc036979f9dcc6dc94f52cba4987c46fb1bb53780ba5c38cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888f38e3ad474711128f629280fb84e9f44a0d6c411deedf04f75869b891934f`.

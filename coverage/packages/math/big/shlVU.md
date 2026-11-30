# Independent review of `math/big.shlVU`

**Verdict: FAITHFUL**

The compatibility wrapper copies on zero shift and delegates positive shifts to the native left-shift routine. It returns zero for a zero shift.

Pinned Go 1.27.0 and compiled Lean agreed across 62,304 shared rows on darwin/arm64, including 2,304 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checks five literal rows and 512 cases from seed 379 with an oracle that routes individual bits. It rejected six altered observations. The replay checks matched lengths through 16 native words and both exact aliases and separate windows, including guard words. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-shift/review/main.go)

Run the control with `go run ./difftest/math/big/vector-shift/review`.

Evidence SHA-256: `d8ce31bd2a009076eebd39d1a7e104611f6d7e11dae106f54b1fe3c3627b4794`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f54eb389cf9ca3ab2e1bac64683d769bfa18e21248b83355bbfb584a760d4ec7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d2c5f81040487f38d3ea92c7ef0851eb8579bdb35d172e7f6f5faca339fd0a45`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `edbf6b81e669520294b83d53521f97d7cfac8b82aeb40bcbb49d5a51a4f4e251`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c178b16349effdb6555cefebc85f242de123af0903e2a1e63bbe5e00280c096`.

I independently replayed 2,304 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `66554fc8ba617a6a0e161eaf06090698d13ed65f7a192e38e48ff3f1ba6520ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9cf1a4c92b4b26736ff9763176a9e1aa4edb456d8532e597f840a204e9bb8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86997fbad620646fc26c80e504518e8ac3608abd104c6c384bfef12c74ef9a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b741ef849e494f2dfd664bbcb6919b58e66aea6dcfc9b9ae6f20ef85e0c02b11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98859c396fd755111c3265bf8e5bb5ddb1c90fbc10fe1d31f213b001e99b391f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39e5557beb780337fbfaab9171faa7a0fc0ae2e72a28ea19ebcbbbbe5121f986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f48f2db5a6a5f98722397dd65460a457e0cb8267da528136427612d606e8299`.

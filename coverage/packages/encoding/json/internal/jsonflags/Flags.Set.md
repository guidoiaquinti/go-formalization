# Independent review of `encoding/json/internal/jsonflags.Flags.Set`

**Verdict: FAITHFUL**

Evidence SHA-256: `61138cd52fb1e7e908a6f9f5e476ea0c8490c754c469d38d366cf316177a9f3a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f867ab8794c48267ed453946446a58ce16392905b3316d985477015cac5799b1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `af5410e0a766dca3765bbb743a18b1b7b57ccdd388ad39e09c78d2abd0d55277`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b6ad7837214011df2f4e772674b9c159f4444a6f041c5af5738b3dea3d989e92`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `196d680a4460a5dc1c538478049d538874c9c34df3ae20e25ce8e3b3aeb8e519`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d01c4a60184eb7a838fdb407ec13de32b1df4be80b5adce7e863e9070610e71`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b17af4061a77c5cd8af29e641fe36718686a1fb0939eaea2e4f53faba5ba83d8`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `12e838d8d9a59f512a2c9736df7569b7691e26e917daa9f74eb32e6cf2e40644`.

The low bit supplies the truth value and is excluded from the identifier mask. The source adds all identifiers to presence and replaces their values. The control rejects leaving prior true bits when setting false on two fixtures and treating the low truth bit as an identifier on one.

Pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,768 fixed and 60,000 sampled rows, using seeds 17, 2718 and 65537.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/internal/jsonflags/flags/review/main.go`.

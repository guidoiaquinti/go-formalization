# Independent review of `encoding/json.FormatBytesWithLegacySemantics`

**Verdict: FAITHFUL**

Evidence SHA-256: `0de6bd467e78a4c5a0c9ea56a919be5f3bd52393964b46c0efee4a7df96ea6d8`

Reviewed pinned Go 1.27.0 `src/encoding/json/v2_options.go:313` and its flag definitions in `src/encoding/json/internal/jsonflags/flags.go` under the default JSON v2 build profile. The constructor returns the dynamic type `jsonflags.Bools` with bit 32 and uses bit zero as the supplied value. Direct native calls exercise both Boolean branches and verify the exact representation, which matches the kernel theorem. The independent literal comparisons reject a shifted flag or flipped Boolean bit on either input. Effects of applying the option to a particular encoder or decoder are outside scope.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/encoding/json/legacy-options` passed both input values for thirteen factories and the default profile. `go run ./difftest/encoding/json/legacy-options/review` independently checks the literal binary words and rejects 56 incorrect words across the group. [Independent control](../../../../difftest/encoding/json/legacy-options/review/main.go)

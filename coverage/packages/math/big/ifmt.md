# Independent review of `math/big.ifmt`

**Verdict: FAITHFUL**

The pinned formatter separates the sign, takes complete native-word hexadecimal chunks from the right, and places an underscore after each removed chunk. One exact-width word has no underscore. The literal cases distinguish zero, sign, exact group boundary and repeated grouping.

Pinned Go 1.27.0 and compiled Lean passed 60,390 rows on darwin/arm64, including 390 fixed cases and 20,000 per seed for 17, 2718 and 65537. The independent control passed five literal fixtures and rejected five altered expectations. The scoped kernel audit passed the registered properties. Scope covers normal signed magnitudes through 513 bits and printable ASCII names in sequential calls. [Independent control](../../../../difftest/math/big/nat-debug/review/main.go)

Run the control with `go run ./difftest/math/big/nat-debug/review`.

Evidence SHA-256: `eb41020ed426dd13670d4dd11b825e44a7094de906ef435e987e4ad1315f8b6f`

I independently replayed 390 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `2448ff6bf46b53cda829bada77dac207fc5f0fe4480ea364c5e8307a93881709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe03d1695e038fb2e0880dd87abc5aa52a095fe5510578b2f0ecc8cdd32b310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92dea49741f0a05cd75f4f4708d241bf2be9c27ba5798e2dd3ddd2da5bef116a`.

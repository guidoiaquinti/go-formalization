# Independent review of `math/big.roundShortest`

**Verdict: FAITHFUL**

Reviewed author commit `3b94730` against Go 1.27.0 on darwin/arm64. Both the source and Lean compare decimal digits using the symmetric half-ulp interval around the normalized binary magnitude. The parity of the normalized significand controls whether the endpoints are included. Fourteen independent literal cases reject fourteen incorrect results. They cover empty input, inclusive lower and upper endpoints, strict boundaries on odd significands, carry into a new decimal exponent, and values below one.

The pinned public witness formats 32 at precision four as `30` and reparses it to 30. Parsing `31` yields 32 because the preceding binary spacing is smaller. The claim follows the pinned symmetric interval. See the [round-trip finding](../../../../FINDINGS.md#mathbig-shortest-floattext-can-fail-a-same-precision-round-trip).

The focused replay passed 9,751 fixed and 60,000 seeded cases (17, 2718 and 65537), with the rational interval and coarser-candidate checks. The scoped kernel audit passed. The scope covers consistent normalized Float and decimal states, precision up to 192 bits, and tested exponents -1074 through 1024. External backing and resource use remain outside scope.

Run the [reviewer control](../../../../difftest/math/big/round-shortest/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/round-shortest/review`.
Evidence SHA-256: `689dd4a8771afad9a83ed696c2428028d1549a19333759de846c236f39f46a81`

I independently replayed 9,751 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `b8d3fad4b182ef556a5eb0c7705a797b132c9b01738857d8eb78eaf2a1187169`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `217a924ca697263e3df011254fd410a4330b60f0733df31248d9265e68bd54cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f070ea489e201120865e2857ea83e851053f929882f82bd7c76c83b5a35b874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2c871f114fd14d0778d7d85cfaa5e1f4de3e4a28f7f1f2249f50dda97edc69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63d0cdb93c91790c1a114f124dfa29a4f9b276f3ce7434efa7d134ab7ac906f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df89bd2048f284e0465d3911dba722d24295f5b0e9155ac9520289d6319efea6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82ba484537aaaf35f0380d83355ce98484539771f7ac7b11f1fe1de54c7b885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7ac342d3de756b3f22e50a4ccb82b5bf2246820c704dfa8b3a142120ae973b2`.

# Independent review of `go/types.Var.Origin`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Returns the exact stored origin when present and the receiver otherwise. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected always returning the receiver in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `fa9a22e5d1869e9580fcbddf0a1d9276ab98763e59c88182b151e9506b04f1d1`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `939c912bb8bdbfa5cfb8edc1d67abb47a3a420cb15cc9ed8e1a60df159dbc64e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c821da64d708619dcf631914dbea5090427e8057956b223e714d4f35e5f65842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1929544df90e33c0bf448cd342b0f069272140f436d131d334b7b18518627d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533a86d091142f52a48072643d9bf6e6fd3616a3a61769d848ff77b32e55ddfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc52355d95709e070ebc3d80e0ebf65b3e003c117e54a1dc9e4e3dd62cc10695`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af882b59323e9901790b4b7538aa3c67f271848cd22bd6df2d21381187457c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf8ff84666b1b0e09b6c113c28b9103e3dea6bde2cb13b0ef71b68c2255f90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871469f115c241b9144f0fcc82b4bf77e0b4f9c39fbf9604badb4520690b81a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c4299d2c1223d507678bd67757529d9963e6671dd5fe28bc37d395c0c22cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96e8f96ba7cb28787c6b8abb6970282fcaaaac3342c3d436754bdb853bb7384a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b6c9c8301d8f56d780c7a8384863317bc6fc06f0769a22c000d3e31fe96b1a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `634c123e7a9a8c44206e9efdf8f939a1ce522a36a96563012dc57f6b57bbee36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a809507f66f4028403f658a94bee25e0fb559f66e5ae55fa24ae99a742c65061`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de41ee0292dcf0d6889d3278018e89bfe6b7caf7f5aa4d571c4409afcd13c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c5d3f75e3987caea4046a7d32af7a06fb715e5337d594f2ba76c7eddb5b3e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d9440c622c7b023bf8dd4f1585611f6bf845d9a3879fefc38b39c93821c65c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656dec6d10e6c618431cca9daee7c633e61f140bb7fa26b556471bd1c84cd9c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `508fc598dea5cc95893cd1e11997ec2222401bbd26a3e481b91184c7750fffa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3848a547d5e211de1c9df1da7f4abb7313166d5cd0d878c23ac039e6ec2116e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9207a604e046d68ac2e32d0be480c6f6ae0a7f9c524c80b7c83d624ccb1f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6206f571adb7872c9da785e2b74e097ffcc2061d2b5ebcd2667678cd283ca1ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758ca113b859256e13a9882aca70d326d5da20dc7334dbfd41ca0e247de3da94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25fbbffb29674ad9bafbd5df9ff955db27ef7125f2ecbbf3a3615eaddf8e50b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0693405bed396d396964ec22765344b4cc24368eafe401bc7cf2bda8043407`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6222313124e5aafb16fcbdfd910bd413c098ac8b211f8d1f4f2b8bccb57dc7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c855bf0e5f7031d7d1b154e7ca719fbd068bc99bdf2387f84623477f4518710`.

# Independent review of `container/heap.Init`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `043692843799330acc5322c5683a34a7e5feb03143b9bfb44b6cee637f9e6df0`

Independent revalidation passed 61,032 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The source calls Len once and visits parents in descending order. The proof carries comparison replies across sifts. The controls reject ascending scheduling and resetting replies. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 1,032 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 4 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `6081cd464e11f5a04e7b4191075c0eada5bede2c04261e5ed2da5f920a400ec7`.

## Independent replay

The pinned Init schedules parents from n/2 minus one through zero after a single Len call. init_decreasing_parents states this order and the running comparison cursor, which the one-based oracle checks in the complete trace. All 1,032 boundary cases and 60,000 seeded cases passed. Four controls passed, rejecting root-first scheduling on two cases and resetting replies on one.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Init`. Scope is the registered normal-return callback behavior.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ccb75fba918ca6c1a771839313a64a190c56204cab02e9f82bef5e42e6c598a1`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `21224077082f6dc15a33f52b0575d907bfe6d82ab4b684e2a7997e593c13e6ec`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `882bddce19bfd9774d54d5353c2c4d6575da1b4372426213989b72e888244c0b`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `74005b418c99bf7e99444ba235d540e0f2db74df4aba715ddc4fb5b75853e87d`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `e71f371dbe327d85398f1e3e6c60a360b3336357e553c7b547613b787d2d7876`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `5a7e0f70dfa2e66a1e400d3f8a5aa49bd11e177b5c9c1d225c7e7f4279ba8330`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `3b2e5d8f41f4e29fb2d239560c6dc1e9bd10efeb1b260ba93200746bda0df490`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `945a2570fa448c3d2347bde6f5c763e8025842a24c9d7f2e80be0e1ef64f270c`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `06d31725a87e417729d6389154fa6557754a3a92cf945d7403a9c46c611a0f48`

I checked that the predecessor in initSifts visits parents in descending order and that each sift advances the decision script by its Less count. The ascending-parent control failed two of four fixtures and the script-reset control failed one.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `64380a5985d14333ed0645d0541ac4f269b1a2119543991b448d201529719bdd`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ed9fd26263cdbf7d2f170391a4fb727b3d284e3cd0d225fb3adb83c886188e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b487c8bea3d0d3c7269d2f246f8d743fb371695bec831cf181f6267c033f4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714c14c939b95b6f4a16a3c900bbe27f85acfd8e00f88d47787ee14ed1c43ff2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c524e29c0c8d1bf022d940ce16b67ca7c04e45a5acbafe096e2322523c6c81b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423437231779b4ac17550d2eff1c6974e9478aeba98fa066af61182f9859ed40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a661c9c3b63ea2c11ba85a6811242d6be5f63cc6ad1d5cc85bb51f47bcbf97ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa990c122dd474d9a781d95baf95848d7a0ce658dbdfec536c4426a03c2e1e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d5cbf216a98cb788be3ba088cfdecd34fcdb0b05e3122fb3a33794508cc0411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd9c8fe82098d21cd713111933f8ac306e424719deb741d45f2ec6491f2aa38b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b213c687601f2229a291abb462896fc3d363c4d49d35643c37bf9ce1dabaae88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15be24efc5eb7870f9172da04d662b85290e9722b48d737e3a4dc073842d7aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f88a9e2fb3e1b02a2354c1eda42c245d9126fab7dbb9ea199bed6bc1dc10656`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c36067b7ed6d3417151b776091452c39c632a95a6b5d3f4e0c7e83da663426c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6058cba578eee81ca94987f7c892e392ebd855a7cdebeecd29d6f6feed94581f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91b4513cb9ba0fefe80aca32a82ba785cf48aa1f978a130b5d0f3986f60b2d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4a79b0d09de6c4d161e77dd4d48be83b560d8043ea9be36c39686af7533fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376cb97abce2e16a1c745a7b3456d42222481ea7b6e980e4741f8bb025c4cac5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2b5cd543dfdc8a05ec417e320999556eadf75817d1f84422dfd1d895266dc75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1cee0870d874e8e727a21d1c6cbbab47ac5491f1e951e13ae2ff0bee1196d26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f512faae39011728e20489b7a866b850f57196e455c1bd36ee26280c1ead85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b3ceab9550c2702382ead2c3888f5472d6cac2a533f85e2ce0dc085bcc6b4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67b7e4f1f8a52d45ac798bebb24b11c863529e0a61235ea7aab8620719f55d11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdd819ac627f3b27e2472f620eb5bed5e8031a06d9c00864e210c3c3b10646d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3390dd49b62c0f7a85dc87035f2bc88b412b2586b3bd7ddbff5415994673508c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b28ea953f67e8a5b0be9c0f812595b1e17c5fef37542b7305ac6c2ca84ced80d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32b6e888c0ba1cec9d9d0d8de58d4a5fde097515463e63c7615dda92214b257a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9deee8724a0eff100072cb8cbada4681c7297f8b1239f140aec8f0fb4b12992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84128b1398cc5a149cdf3652f7f88aea59fb43614822da1f233e4614b861e1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dc0f11757380342b1a63b0d0b7418567c88c80f1ca3b0f3652015b5d0589a66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4585e01aced319d6b23e1e065049b4607bc5916915d1a1cbf86175d54a86f9f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e155f17388c8bf36970704ff7c52fbc5428388feb61e2b071b68563d34d883a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `149ef8f57d39cd418f11e641e7e9bb593eec21648f2c953f3b51f751e1d9d42c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41d186359d244d2f34e743630547af7a2655457917d86dba922814ba4cbc9562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe3f1845830596d2a629bcc5163b20b6a5ca4af60b3efffc13f9f29c4014c6f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5e7a35214978bd8a88ea2cde35e80bc5776388e1a7b380885387b6ba4ae2ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a882cc8050f74060dff68b8b1ec443e86fc1b41d0b791cd09e6ed397284d58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82bb2be50aed0c2ac6409377a1242840fcc88a7b1fead57c303ec4480271824b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a267c60f8452769c31cde4279fb333e92033b45fd20a845e4f8b680cc7f12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cd51ff89d3cef214108aab44b7251fdcfd09ad9e2471fa171a56787e2ae69f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33d029eab2cd2ff74f69cbcb5f305ccd9bf7f444f7a6afdad9630bc2c0c3e139`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5344d213201db6ad87048125cefd6fe77e831d5322a555fb3c422c90deafbec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b068acc0d8a95124da46a3c6af6c19822914d785666fff07d3cf6e6c6c3cc4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce402d623c3fec1d5e17b4ec7950461986f87396ca07968e1e0ba61415024f62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cf9064008226e8464116524cec72a5fb2df2262eb3f867dcc8486c78ec06915`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8915725ad076d44d804769fda376a8fc77d9299cf02c93e9672514b2aca0d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d60542a9506781dae8c2a7f9242c21fdc58cb3fa11a616b221f2be20697250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cd6bf65625c29fc470558526c166996b1fd3edffd4c60837f2768c2ef5f3c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46b3dd14c325fc63e7fd7830fe1fbd214f8e3dd13b8c2e28b4c4ce50f4e5ed73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da56b061a710d7d34c19ca3591dbb6864f7af2aff9a1e2714adc3c171c221547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ba56136fa10bb03eb28cc671ff5694aabfd85577af80d50a67f4f79f09f2bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a0f916eb983b69d3e01ef9986e555622924a02cfdbfb04de672d3e327dc2da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c79cccc0b345297a82711e222f74eb41395df85b80de7cac28c7ffaad411e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf25a5b1b75b74f109b97be6fc3f4acd6f5af0b12096da5c0c765f1d5568ddf5`.

The pinned wrapper reads the length once and visits parents from `n/2-1` down through zero. Each sift starts with the next unused scripted comparison response. The model advances the script by the number of `Less` calls in that sift. Lean proves the first `Len` call, its sift-trace decomposition, and no sifting for zero or one element. The claim covers normal-return traces on nonnegative lengths. The heap invariant across arbitrary callback implementations is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/heap/heap.go#L41-L47) · [Lean model](../../../../lean/GoLean/Container/Heap/Init.lean)

Pinned Go and compiled Lean agreed with the independent one-based ancestor and child oracle on 1,032 boundaries and 60,000 samples using seeds 17, 2718, and 65537. [Differential comparison](../../../../difftest/container/heap/init/check.go)

Pinned Go passed all four reviewer fixtures. One uses a mutable integer heap and confirms the resulting contents and exact bottom-up callback order. Another uses scripted replies that cross the boundary between two sifts. Visiting parents from the root first failed two fixtures. Resetting the comparison script before each sift failed one. [Reviewer control](../../../../difftest/container/heap/init/review/main.go)

```sh
make verify TARGET=container/heap
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run difftest/container/heap/init/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Prior proof gap

The differential and control still pass against Go 1.27.0. The
`init_sifts` theorem delegates its entire traversal to `initSifts`.
Its theorem statement leaves that helper's callback-script consumption
and parent order unconstrained. I changed the helper to restart each
parent with the original script. All three registered theorem
statements and proofs compiled unchanged. The exact differential
rejected the change. For length 4 with only the first comparison
true, the first sift compares index 3 with 1 and swaps them. At the
root, Go then compares siblings 2 and 1, selects child 1 and compares
it to 0. The mutant rewinds the script, selects child 2 and compares
it to 0. The registered Go control independently rejects a script
reset on one of its four fixtures. A theorem tying each parent step
to the preceding sift's consumed comparisons is still needed.
[Exact comparison](../../../../difftest/container/heap/init/check.go) · [Reviewer control](../../../../difftest/container/heap/init/review/main.go)

## Re-review of the repaired proof

The new full-trace theorem specifies the decreasing parent schedule as
a reversed range and uses the original comparison script shifted by
the accumulated count of Less calls. Swap consumes no bit. I reapplied
the script-reset mutation. Lean rejected the changed recursive step
when proving the schedule equivalence. The exact Go 1.27.0 darwin/arm64
comparison passed 1,032 boundary and 60,000 seeded cases (17, 2718,
65537). The existing four-fixture reviewer control also passed.

```sh
make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Init
```

## Exact independent replay

The pinned Go and compiled Lean comparison passed 1,032 boundaries and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. Four reviewer fixtures passed. Visiting parents from the root first changed two fixtures, and resetting comparison replies changed one. Reapplying the latter mutation to Lean failed the proof connecting the implementation to the decreasing parent schedule and accumulated Less count. [Comparison](../../../../difftest/container/heap/init/check.go) · [Reviewer control](../../../../difftest/container/heap/init/review/main.go)

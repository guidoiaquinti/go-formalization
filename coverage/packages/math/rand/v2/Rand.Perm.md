# Independent review of `math/rand/v2.Rand.Perm`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Shuffle.lean) · [Comparison](../../../../../difftest/math/rand/v2/shuffle/check.go)

Evidence SHA-256: `2932722cc1c3b27160b630ce674c1eee39e61e862d0082576c8cc0d1e1b432a8`

## Independent review, 2026-11-28

Go allocates and fills the index sequence before passing a swap to its Shuffle method. Lean folds the same swap trace over index order and proves the singleton output without draws. The differential checks 5,760 fixed cases and 60,000 samples. The shared control rejects returning nil for an empty permutation and using a different pull count on source failure.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `ba08d51ec072e9cda4d4f0ad1bdb92e83cd0ec9b105c6016fb509b6e4346075e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310331e705be0c3a288331fef55019c5cfa983ddd5d1059f986e8ddf05b3b28a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `028912f8eb1a1ef9d278ec7fac440815407f0ee61f8013eee3fda7b3d25e540c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d0ff5ed7740982ac35650c1c688e19c44a4e2fcebdb57f14eb84a4946996994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dca0e85a742573bf8ecdd0b2fcf8b679f728f0b0d030bf852bf15890526b057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe9a5e581804f7283195d721ef8b017f715822203e718a79f7e193da176513bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7434e5d13b4a2dbb2d6ce35c60bb62a13cee04b60c9f0af42dc055bb4c3713ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85c58e39a6c71fd4a71162bd58928ada6e0afaff849c029bc374d1c400a556b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a745faccd322e278700a635ab223c45e0c26ae181b6c01added719681cf9d874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4a558b51e205abc99e808e17ba20ace318e59234642aa2f35c9321fedf75bbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1b89416839e32c001433cd5dff9f29bf43dc3fc7642526b80a3fc5a36521fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c140d9d7e052f8e2e70ce04c383d18d7d4d0b98afb3af018444263622cc08c23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf9d59c9789d2fb68c98fd771feca1a4726edb885f812dc4bf20ffdca3026d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8191f2fadb8a69aec36400a3915898cbc6b9cc1301dd4a36c6468b260e0fd55b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e9322988d7f004bbbea434053cf214f418b452ae9c01885ed06994990d0979`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0813db2a7b0c9a8b5d9ef4d7c1fff7ad6af7923bc2c50560609a3cb7738d7e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51decce807ba6a1b9cda8e03e53e1e640eb0079be87228ce4b305fbd045db9dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc0106df28a9f541837619165e761be60b8957dff1dcd8b5ffb46758e92bbba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a508add92bf6cbecf0b9b73a0ccacd5e30779a64e3f68c3cf1bbb1154edac14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02dae14fa3c4b1a435c10152d5f025cf3600dfbe1cdc8f56241456e9e2d0b9f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2ca4319f3e3171032319a407832071da00862e95d2f96ca3767ec7ba885d386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575fb9c2dbdf4c071ba72aa2384b6e6a525541aa68cad036a971896328c70413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da58a20f72c713695ac5e817119d40e74ec3734cbb857be7e3bc07c3a8894a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2953651ad944ea3fc3b393a8e8ce7b05e7aee63fd153c21682eb1b1fe7718dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30aea60a491a5e3be85cd7908d4e5a77567d32d937b42fe60e1821fa0d1bf64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51021526ab96bc2cf1c1f9f76fc11eaf26504be7a5dcb6ea753cf09d0d7694f`.

Constructs a fresh identity list and applies the descending bounded swaps. An empty successful result is nonnil. Source exhaustion prevents a returned permutation, and a negative length panics before drawing. All 65,760 author cases passed, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Shuffle.lean) · [Comparison](../../../../difftest/math/rand/v2/shuffle/check.go)

Eight independent native and Lean cases passed, with six altered observations rejected. The fixed bound-three draw rejects an initial zero and accepts a low product exactly at the rejection threshold. The scope uses feasible native lengths and deterministic sources and callbacks. [Reviewer control](../../../../difftest/math/rand/v2/shuffle/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

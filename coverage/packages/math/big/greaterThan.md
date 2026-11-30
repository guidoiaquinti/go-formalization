# Independent review of `math/big.greaterThan`

**Verdict: FAITHFUL**

The source compares the high words as unsigned values. It compares the low words only when both high words are equal. The literal control checks strict equality and cases where the low words disagree with the high words.

Pinned Go 1.27.0 and compiled Lean passed 61,050 shared rows on darwin/arm64, including 1,050 fixed cases and 20,000 per seed for 17, 2718 and 65537. The independent control passed five literal fixtures and rejected six altered expectations. The native division comparison also checks the divisor and guard words remain unchanged. The scoped kernel audit passed the registered properties. Division uses prepared disjoint windows and normalized divisors within the registered bounds. The registered model abstracts intermediate quotient correction and stack storage. [Independent control](../../../../difftest/math/big/nat-div-internal/review/main.go)

Run the control with `go run ./difftest/math/big/nat-div-internal/review`.

Evidence SHA-256: `9da02e6c57ea43f3fb05ddf5383670b23c0c8f1ae20323a76a889a349b80e7c9`

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `fa2a1949d3ad15ce0008274b7d52b74e773ec388a61fa74c7513319403be4be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02f58e9849a130cf53f949de8ec127d5dfb5274b42ff5f529a942f7e92384f9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a11c9e152eabef8ba361e7b3b30136b4b3f630bb51d5199fd483c5a72a218ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f3bc107f5023dc28e6704850ad57693bf8e8d8f0c486d28741c8b79d94d00d`.

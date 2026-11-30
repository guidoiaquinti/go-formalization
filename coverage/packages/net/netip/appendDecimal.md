# Independent review of `net/netip.appendDecimal`

**Verdict: FAITHFUL**

Evidence SHA-256: `25623a415ea62caa776b40acc5c820ebb4c09cefa70acfd34485033473aafd06`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c906530682d058e36d032db3a83e1872477eaf9f212675493bc8da339194459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30df3230c72dab756166d84874970675186bd448e3cdd9b42e52748c9e6af4c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4eb3c64e77509dbbb5a3705906210ba5dc344e4da3dd385fe80d03f10e89208c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fada0a0dfa00fccdce415e93b0fb89059ea371741638521c0ff4edce69d0a7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccbc18425d621b4c803788c61597b28ed4d59be3fe18ae005542d7f08f60aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be1fa313c6012fe75967a69ec49af9ebab555f9b4269bf3937a276fd9a126f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64ac28e84dc54647579f0bf366aa643a6d3a7ae2f73d6accdf63bb37ba53a60d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092600fed19db0d0232f4c4e1f8fe075ebcac02f29f42c0a87756fc714a34ba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bc509901125dd657836e5447f09f5202235a8a1bec4c2964d00c1b082ea66be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5ede4351646bc4a3579642cebbff7193605a7d589f23b21df01c92fad0e3818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35884b09ba5b9922644a8be3aba0d23943ac2898db8fcc226e2d2a227146fab4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7589d21bb025f99473c63776b25999dfeed722775d0ac20a74e5b93f7998480`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa4bf6fe93107417fbcf091bfc0b55c58ceb72e629db8e01804e1552d24d4a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eaed555440f79e883c236184e6acc782826f1b27eedae995e50f3b50723d61f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10b63062e863b857d31b856b5941c20781d25de3e06e664b81abb4051731ce88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968db5d66ff80fef55cb212f878f7ccd49922efda3cd05a87cb96c021bfc5b07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6935f4a60d21d9aa520be120a0f0b82038c8c915e525c4c268c07da161ad6b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd8ecacc05413bde910bf12a235c0d546245b5789f558aac6a8670ab156a1eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff7fb5f3b8fb4ec19c84436b4df1ad420dea98b924efee4c19bae5fc33f4b860`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8129a9c9c02ac1e05f692fb711a7bb5b7bf8da8eeabdf05167142acfaa75e959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b697163a8e41714036bf6c268af1523d49ed69ef36bc8403328b4a94b5c4e6c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85a69c9550877420355ab57cd75027f249139c47e4c7d25011d20afffe2ddc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f570a41a1a8e9a498869af2f78c85e39e719658c8cb23011713c66195e69e97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef8bde0b14fcfa98f17a0e8a737f0d4b79bffc9c8216c8f42e9d1a0824f41c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c040732ad04e872e5edc453b24be4d01b41ebb0904e71b2ae370e4d3c92d434f`.

I checked evidence commit `d3b9e83` against Go 1.27.0 `net/netip/netip.go`. The decimal helper takes a uint8 and emits each digit as a separate append, with the hundreds and tens gates at 100 and 10. With two spare bytes and value 255, the old backing receives ASCII 2 and 5 even though the result detaches on its last digit. The model preserves raw digit contents and agrees on whether the returned slice aliases the original backing.

I ran `go run ./difftest/net/netip/text-digits` to replay 327,683 rows per declaration on pinned native darwin/arm64 and compiled Lean. The corpus exhausts every uint16 and spare capacity from zero through four, with the low byte used for decimal, plus three nil fixtures. Five independent literal fixtures also passed with `go run ./difftest/net/netip/text-digits/review`. They distinguish single-stage and digit-by-digit writes and check exact fit, zero prefix length, nonnil empty backing and nil backing. Allocator-dependent growth capacity and resource failures are outside scope. [Independent control](../../../../difftest/net/netip/text-digits/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends one native decimal digit at a time. A single combined append changed the old backing on detachment in the control. The differential replay agreed on 327,683 exhaustive numeric and buffer-capacity rows on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e64a2258e1ad59e3baea9094374d5b1d84b55658cb58571b9a051de29031ada6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

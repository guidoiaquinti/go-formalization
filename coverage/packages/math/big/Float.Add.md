# Independent review of `math/big.Float.Add`

**Verdict: FAITHFUL**

Evidence SHA-256: `1cc0714891718229d463775ea0eb82a1894c1c899c349c8c939e81cc197db3e9`

I independently replayed 8,192 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `78308596fdc478aa6d9b5b218614292a420293a4e68b916e7b9de0d1e820844a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1badfa245726835c0533e72a77b4203452feb71c3a15cf9c71dda5348cd6d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626470028922bd1bd1f4646a35ecb1cbdfa34ac808a15cba21641bc02098179b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cb7d962c954be0864c77ed0b5da29ec762ac82f425ff632ac133dd5e3c3ca1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b048dd81bcf547e5cf1d283353c0e94726b9d17e0f2cab7d01d24985097b2e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a2381e750a604245b345ae7300158cbd9b55e34d5bbc1a918187bfe11c58803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc44d9dda08eca16718454e7b38d88184597111c2dfc7c8cb22850103b9bd784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c8028dfa4e48a22ec7bed7a1c96d1cd593207236c996bb478c780e71daf465b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00429c65c722fbec494c07c7dde512c7c854cd9cca7d980e864826edda259a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d81cf1fd9bd0cfbdd988863762a7ed5f981eac105cfa211f57940b8bc4446ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c51670a023b76d2193c585f9c32498f8c4ffd4a0436e8d974e584eabbaa811d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8836ab831b9f6753563a6e8c78ee598a44c8817a9ba393e4c4f92227310d9cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4bb5a920bbe188008244d892d7bd22838f50a1ea171a01ce8566d2b8084ecf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59f37c22aade29adfb52f760d2db39f22f0e2c7659c42b761896e334bdcc306`.

Adds exact dyadic operands then rounds to receiver precision in its current mode, adopting the greater input precision when receiver precision is zero. Preserves Go signed cancellation and nonfinite rules, including ErrNaN for opposite infinities. I checked exact dyadic arithmetic, the receiver precision and mode, signed zero and nonfinite results in the pinned source. The native observer compares sign, value, accuracy, panic type and message, post-panic receiver contents, returned pointer identity and preservation of distinct inputs.

Pinned Go 1.27.0 and compiled Lean agree on 8,192 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Seven independent literal fixtures exercise directed cancellation to negative zero, directed precision rounding, zero minus a rounded number, all alias profiles, and distinct infinity error cases. The reviewer checks reject a changed result for each declaration. The claim covers the registered exact dyadic range and signed zero and infinity. Exponent underflow and overflow are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-arith/review
```

Evidence SHA-256: `Evidence SHA-256: `21e2571ccda0b21025c9a264d47dc1c4dd9a06a660aa379b1a397bad80313e64``

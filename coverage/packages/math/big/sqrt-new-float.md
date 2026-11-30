# Independent review of `math/big.newFloat`

**Verdict: FAITHFUL**

Inspected the pinned Go 1.27.0 helper in `src/math/big/sqrt.go` and the allocation branch in `nat.go`. The fresh zero Float has a nil mantissa below the first word threshold. It takes two words per complete precision word and requests four spare words once it allocates. An intermediate length of one cannot occur, so the single-word allocation branch of nat.make is unreachable. The registered theorems passed the scoped kernel audit.

The pinned Darwin/arm64 replay passed all 8,193 requested precisions from 0 through 8,192, plus 16,386 model observations across the two word widths. Native observations include initial Float state, zeroed allocation and independent backing. In the pinned native process 16 callers released together agreed on the first cached pointer and subsequent calls returned it again. Lean represents first use and cache reuse. Scheduling, allocator internals and native 32-bit execution remain outside this replay.

Independent controls passed seven literal Lean geometry and cache rows and native threshold cases at one and two complete words. Writing into reserved capacity confirmed separate buffers. The native cache control confirmed exact value three, precision 53 and identity reuse across calls. Replacing truncation by ceiling changed four literal rows, omitting reserved capacity changed five and returning a fresh constant each time changed seven.

```sh
(cd lean && lake build godiff-math-big-sqrt-storage)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/sqrt-storage/check.go
go run ./difftest/math/big/sqrt-storage/review/main.go
```

Evidence SHA-256: `7fa6b0e912c4056aed8cfddcf2c4ff5d1607fca557ff3084fff76f1fb38e032f`

I independently replayed all 8,193 registered square-root storage rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `b87951fa8eee2612531f9e5bde4ab6a38d887308b2ecaae88e82c58b61d4ec33`.

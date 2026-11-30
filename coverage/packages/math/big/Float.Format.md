# Independent review of `math/big.Float.Format`

**Verdict: FAITHFUL**

Reviewed Go 1.27.0 `src/math/big/ftoa.go` against the Lean formatter and previously reviewed text wrappers. The source selects the verb and precision before rendering, handles the diagnostic before padding, counts sign and text bytes toward width, and gives finite zero padding priority over left justification. Positive infinity permits the space flag to replace its plus sign and receives space padding. The two registered theorems assert exact output witnesses for negative zero and positive infinity with a space. Both passed the scoped kernel audit.

The focused build and pinned comparison passed 11,232 fixed and 60,000 sampled rows with seeds 17, 2718 and 65537 on Darwin/arm64. The comparison covers ordinary direct, successful `fmt.State` calls through width 47 and precision 13 on signed zeros, infinities and bounded exact dyadics through 96 significand bits. The result is the final write bytes. Writer sequencing and failure, nil receivers and extreme scales remain outside the registered scope.

The independent Go and Lean control agreed with eight literal byte strings. Cases included the unsupported Unicode verb diagnostic, a negative infinity with right padding, `F` fixed formatting and the default precision of `E`. A temporary mutation of the Lean driver changed four independent decisions: the `F` alias, default `E` precision, positive-infinity sign selection and the priority of finite zero over right padding. It failed four rows, one for each changed decision. The restored driver passed all eight again.

```sh
(cd lean && lake build godiff-math-big-float-formatter)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/float-formatter/check.go
go run ./difftest/math/big/float-formatter/review/main.go
```

Evidence SHA-256: `8520e3bb96b2f8bb964b3f79501cc9cea2e2e6fb0769e40915800072e9a735a9`

I independently replayed 11,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed. The scoped Go driver, Lean model and controls match the isolated files. The recorded width and input limits still apply. Previous digest `e985091c87296bc0c2be6c6e7f564e75db2ec8f030e35a038aaa2901f808feea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d7a37eaab619484c4ae8fd3d96d07d1d368e5333817c6cc3d8d2e40fbef1e6`.

# Independent review of `go/constant.ratVal.Kind`

**Verdict: FAITHFUL**

The method returns Float for rational representation, including sign changes and zero. Native controls construct initialized big.Rat values directly.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `7caa951c0161909877b0d760a16a6482e48ccbf3b154c42c85d58a4e13808746`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `224c0e58250331f2411821653b27388f014d109d42e01b967c31ea12b8785b1f`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `1aa162009ef15a0248e2cf44ea733260bcebed695f180eb494a563dc387da810`.

The rational carrier returns the Float kind. The constant branch in Lean and the native method agree independently of the numerator sign.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Reporting Int failed the zero fixture.

Previous fingerprint `84bbd38ca6596b8a943325002c2c36a14ba9555326fb4a9a1f46d3f8671c1c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1aa96edf6cdd789760f4051952c98720088853a204d0170e29aa99060c18038`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc2b6fc69f46caa9c1162a730cd70f3269ea842aa7a8678683bd42d02d31c8f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f59e7eadb2963e9742947015da369528ed72d8bdb4fd0d3732a33071f951e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ba178e724d4c1d4ba22b86904d9a546655e018db2fe437efb9b0b58dd767c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff48f7cbe9ec1e12dd2d364634d568ffc44db411881305647cc8df9ed075f19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51803e22634ab4c35c27792fd2f41ffb41b83ea4a020a373d8f594a9d747ff56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d53e55ae0c0da9b64df47013134114d21762ac04fb82268b0b3bd8bafa6c5396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5721848fb232b36d88712bdb32eb3a642388f0f6c4429eb49fc337d51dcce34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bef6bc529d06471adc195045c7e46ee688080291fc65d5bd446f06684b89475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0c3aa040c511f7768ec2cbfcc771326dd6ebe42bbb57a5fe053a59dfbdd647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862b75983f15ba4a69dbf96f2cd5d140ad94121fae6fb640c27ec7930f12aa77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24e00f072dbba393b86f6e1fdd1fe96d8f5382144d5de29eecabf78781cc2cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5e36dede2bbf95cf63cfe61c1cbadc5add6fc4c8b77f3f7effecaa878a0baf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aaa74c95b2f49ee71fd1aeb73cc11a39a266002518261e86c16231caa55d43b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c7fe427310d8d21a97eb0d52e3bda82cf33e90a2690325e8414517662867779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4835375058fc4b69d900761b53c4ea41155bf2882bdabe00cb0fbf6e6ab91b7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2831b7bcb7f8ab3fbcca5085fd82e2e92b763370935e713a72da15ce4c690459`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c41041de86b17a880e015801216787607366d1838d9b083fa48ce045a211b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22cf08fb0a453b1a25ad9b054557d20bbcfac3a68f57495bfdd65e78d430a959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa36b5b035d91acfb3cdc0913df7f9c7cc991852b50a32a7700a1353f5b11e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428230d662735705482be82662d533acda60fe36f10b9da4d6b1e59d6708408e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c80930cd9033e2cc4ec1e1310cc1b917b4b767b254ec003df74c611e6cf6b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f627b67f9bb195d53c95465ea6dca7a09d86fbf8dcd1513117c9df50de2b38aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c8bf77bbab5294318a289f1f846d93c69dbe8cd4c181231610762dba2695961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b1665f8237ef20c9b5cf1be6567001545d4346838619df221d3f44fe65facd3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

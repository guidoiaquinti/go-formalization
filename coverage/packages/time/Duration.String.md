# Independent review of `time.Duration.String`

**Verdict: FAITHFUL**

The source uses unsigned magnitude so the minimum int64 formats without overflow. It selects nanoseconds, microseconds, milliseconds or seconds by magnitude. Fractional digits keep leading zeros and trim trailing zeros, and the source uses U+00B5 for microseconds. Above a minute the source retains the minute and second fields, including zeros.

The author scope covers signed int64 durations and fixed-size or nil format buffers. The Lean model summarizes backward intermediate writes by their final suffix and abstracts the nil failure classification. Allocation and panic diagnostics are outside scope. The scoped Lean axiom audit passed.

Pinned Go 1.27.0 and Lean passed 254 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Fourteen independent literal controls passed, including both signed endpoints, mixed-unit boundaries and nonuniform buffer prefixes. Substituting Greek mu for the micro sign disagrees on 4 rows, retaining full precision after a decimal point disagrees on 3, and clearing the prefix disagrees on all 12 nonnil buffer rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationText.lean) · [Comparison](../../../difftest/time/duration-text/check.go)

Evidence SHA-256: `0096bdbfabc5d53bb6b0a715e95e09ef01589d4c4e12fd956812a17ad246b55c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51197ea6f0f524fb92e03a8228de6664f1593e7ec75e99d9e3bc3a66da3c193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41f8c5ad0457904450bdaadac5c6ea17b9eb954a8b473d8ed92d53d77f3f9470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5d940c914a690a7ff3333f6d84b4a7aac47843ea595cb19f7f8bd9537c39c7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1733332581f71bff9a344929ca627aa220ffd198e33d3b6bb029088e1476eff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd437e59788e695e117976523a5d66f0860248b24a5ab416f1838e7ab5a470d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be38eada3224e6ec8784d6f9df2d98310001441e725e41cbdf645b320053d156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61aedff237e2757e993bf1f1f0a7e98e5b94864b60915475a29b9962f68c1a71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e958162121c428c12e7393a321423758e149ea3779983f41347f1585b16805bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ba136498b9ac7ffb87f6110e8e9f24e62b3034456861c4139348292aa75107`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8da3c55aa42abb345cde91cd9517ec7b3ebc426d0df181a916da208a92101e38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `886c21b7344bc9be95dd8da01b8f234041690370d06273d9b91c76e0e1050346`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a473e541c6d3e8b793377dab1b7b25be7e0612a3a36d932ca4d792aecdcecb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3473baa046e82d921c05511a80f6c6c0460e766247bf13390dee412e7f794366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8d557156b02cd8721d4e5d52252dc8e18fd493242fb0bcc1303732f04aabde5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6881732db66c2e8a052bee6ec15c144f89e2b822e49b074dcdc506d77d12777a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c91fdd86ae6e460c9ad369ab3978955aef101885e2254074f93fdb384f4f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00ff1a4980e883d6edbc0791ba3d17e24988bd8a35607c245bdba05b1154c573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0313a2a607542f6c7631dd7d9c1fe073828d15ca275734e566c9dd53f034801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8350123c2efb8562b06f944b7039f309c1bab91d84654706de5a6af5ac764e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c5bec2dd1cbd04cb52d83261baaeb62d0f6d770be83c555af3ae573ded5f8fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d106dcc962450eba50d0db6ff7d90c2daea4415f51751c7cee2ce59b4ce3231`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ade6fb6909d26f8b4c552b37f1f619e01195644410d366e8d568101abf51c75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ff2ac7636bc8084e786baa949a4510263de628423e80e943a08b673778fe09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d3088ad78ee453423ed16483e2cc802e882cb1185833964719f49c72a7d458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aea8bc35496fcdd7dad2642e0a3d1f37d8809d521c866b90d0c66ee1af171f3c`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The public value uses the unsigned magnitude of the duration, selects the subsecond unit by magnitude, and trims trailing fractional zeros. The literal controls distinguished the micro sign from Greek mu and detected retaining fractional zeros. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 254 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e45e768c83d0208cdd962e897120cf90798374ab626e3c13f065e42633ddaac2`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

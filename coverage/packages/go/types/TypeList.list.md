# Independent review of `go/types.TypeList.list`

**Verdict: FAITHFUL**

Reviewed author commit `11c0a2c` against pinned Go 1.27.0. The nil and nonnil-empty cases distinguish a nil slice from an empty stored slice.

Pinned Go and Lean agreed on 60,630 cases using seeds 17, 2718 and 65537. Five independent fixtures rejected nine incorrect results. The Lean model observes type identities, nil slices, bounds outcomes and the ordered prefix of yields. Native Go checks backing identity. Panic details, concurrent mutations and arbitrary callback effects are outside scope.

Run the [reviewer control](../../../../difftest/go/types/type-lists/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/type-lists/review`.

Evidence SHA-256: `ad1dea87ae87f5f63332aefc80dfc6d267569a559695c238bacfbf8abb55105a`

The current Go 1.27.0 darwin/arm64 replay passed 60,630 Go and Lean rows across seeds 17, 2718 and 65537. Five fixed controls passed and rejected nine altered outcomes. The check distinguishes preserved slice and element identities, nil and nonnil empty storage, bounds panics, and early termination on callback false.

Previous fingerprint `98b4560605267a600278075f0c38288a12004746f487f8cc0b554583053d979c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c13a2c870973cb37b35cccadd46919b43ff032707c19a8a0992ee79ac9c1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f7a4a17b0a2d940c55cf2136402e8f8daab904d5bc24290af41a15bdaf8751d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f496019bbec2998b9c4153de5e96ec1dde1984e97086bd837c3184af0642f0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b7f4348ac1605a6ef67bed2227e17006bf48c634e5b4db5762fe46b29dda42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba72eb717b4c09da2a93fa344093b481a78b3258d764a3cc3b92082f516f6d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a813065ca4c50215864515071eaeecc363cdf16146d6ef7fc2ea151f270cf10a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091ed2f1ae53efda3b0e1a4d1445c741b6c3745eb9410bb3c336a443264b4adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `954f16ef4e88f6562c1a5a1b1697973b250196c989cf9e10c3a1006cd1fd54f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d10051d1f7efdd98982a0b5fcf63a08091c943401ac6d7f145c3d34c5cef79e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3cb1361ff45817eb6a925488cd97cc7dd0deeb39fefaaaa82d215aa5382477e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff6ee250e5c705d41557f9ada66d0be041cb21e0a1f53143749fbd1637d4711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d920dc343fc70973bb822d62d480c6db47f7e3a83ce16be4ea46456e4e6401b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b049e6359c29068ff968020dcb05de7d898605520a9139f52cf9b07d452d6e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4196eddde99e74fbcb1c8b47b246b422178d92e2f6d40b6d6c2ca7cc61ff972`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a52718bbcccf0e885e53898f9408e94946ffa1767ff71efe266a76acf5e278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622c14884219a85c5b9dac08e03b17ad18cc6c7847baa55c92b52477e46861f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `394f53a1069c4f962e90ad0e4edee45c3c4bbef6f3d334af2655bae0f4f1f65c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c010835307ab82de1380dcb02193ef94ea83d2b67996a33a6d3369e246da1269`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26d428aeaf2a2d6f0c189a257e71d2ce22edbfc926d0990f6b7e9f7c95769db2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88572a280272e9f66bb0b45e76279ec19a08705fa53a68446794ec52c810dc4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cff10ca8d70be5af3261f47441c18c7ad1aac2035509c90fb3c588d01242d835`.

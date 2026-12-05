# Independent review of `time.absDays.date`

**Verdict: FAITHFUL**

The source composes the absolute split, January/February rollover and month conversion. Controls align the start of year 1, the Unix epoch and both leap and nonleap centuries as Gregorian calendar dates.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `b5cb418a316d25d8f700dc2fa890dd24715925505156d97ebc396905083ad844`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63c57e45c71d01286627c111dc18edd804118167707204935731f33414256e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b273647ff0322b76ceea9b45ac23e35dfd83ecddafc8d74f835828206529bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c61c5bcf9dc5eff78c369efdd57a0f3ea47f4171e5decd2770645a982a90a6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f1ad5810c7643ad8f93688911c47b53224216f20fe04ec42e93f27be79b833`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b21d2394cb7b48ab94da2d4e4569937907ef90ba0bdab62fcc724c8afd4da9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b06f05496843114658da9425a3339f7e976098e26bb14ec2255eacfd8344e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aae6901b0330138c0552a012713cfd0698d9461c810bc4c2585820bdd47a930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df8bb0ae0751a3f8342b9f158598a12cf436e7e265cfec3720646774b25f1d89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d875cc75cd0b8536805fe9c7fe0421429fcede8c8ac6bbe17875ced5ae26e6e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c7ac507fd5e19e33954312bf200e0b12ea463140389d091d16e16cc6229038e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3cc999f3d7cb7485874d538d4851e1f0520b5dfcb7174aec94ec17e245ad4c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a622af051bc8135784fab373671b6b123f1bcb77aac39db1854238f860e1000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e17bdaeed5c8676660627a65279cec52a49cb7daa4b4175d0d0df24d0762b48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afa9ab68d1d1239c9b2711172e077f7c513b6b75f66fde2e5be68c859f798562`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a761ed73a3919ba828e2b498ed15caa6ca6bd5d5d1193314a3cbb5a3cd438c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18bc349dc6183255d2c4aa7e7ee4d74d464117e02495160d25197ccfebf5980a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52a2bd671597a74390063402bdffc3d284e623e7fe90d39660ccd1789c14c78f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5735c1e0d2455960a48e42dc9f39b0f2ca2487f8b18ad9695d642b008c61437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642e15e53ea245dc3d1f49a03df7d7f53d6eeca7017eb71eada901d72f41f7e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b673d03640363eaf46380d3c7c6cae389d66418e1feeb459798e0d299252fb59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79c08700501f136311ba3cdf7afe15eaf23476a8e2dd4d989e406c3d6dc14938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53db1e330c8a8edb43056deb7b80032870231069c30dd29f7e6bcbd453ce2b47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85555ca2cd7afb9f3a59c4307385065c7d9b46e05b57605b95f2f64dce5b0141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe776c8ccfdb08729dada171a8ff8213bde3dd2ed26200713d0c9ebc28cedbe5`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The composition splits the absolute day and applies the same January and February flag to year and month. The January fixture rejected a temporary wrapper retaining both the previous year and month 13. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f1fe945888754ea378aa3f079d15c406658ac14a67f232a64cc5280c71fda56f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

# Independent review of `index/suffixarray.map_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the tail consists of the original positive LMS IDs through the inclusive midpoint, decreased by one, with all other visible and spare cells unchanged. Skipping the midpoint failed the general proof. The count argument is irrelevant.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned native exact private declaration via same-package overlay. Independent filter and tail-copy oracle observes all visible and spare cells. 27,308 boundaries and 60,000 cases at seeds 17, 2718 and 65537.

Finite feasible slices of signed 32-bit words with valid backing geometry, including empty/nil, spare capacity, and arbitrary ID contents. Scoped to sequential calls and the bounds panic class.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/MapLms.lean) · [Comparison](../../../../difftest/index/suffixarray/map-lms/check.go)

Evidence SHA-256: `ea92df319a5dca8c6493bdfe2bd434e122c9a8977d18b2148959a582a07817ab`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7406658c01815d32982d231d5bb9ed191d72da74e879c1c04307c9f783f7db78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `662356ddbad2445cb5099994de12a1c886929a849087d33719b67636eb9f7d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef799f1f70e898ce253362bc2624f0144a1366c05397aa3294f6bf2f595e118f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73938b155accd3a97f0a8c0a44209ab28ed8874a7b3a0d14dcf5d8f4b4aa85b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c2c01796f3c0c381871abc4b5a604566e5f10328eeb2edb9012274d2a75392`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ef6c51a3a144af17c0be34fa2d9f1a9efcc21ab3143a75dcb49bfd5b9710cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9740253a7a0f61f79119fd8b265589caa52c504204d4fe6029137d780509f2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14d91380f47fe8857de772fa8ece38d19d068f9018972a2f08ccebcd1fa7bae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2dabf34e4bc8f92307f4cbf3910a416582fd0a6b249264cfd8d47cb2aff5a495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a58355711662820d94264e4010a2cb187824417946c9faa95896c2585a76980c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4393b547b2744a29ebfee24c22e2cebe92a2bc03c97051ebc06dea1514de8f4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b39fc257ea0da1b2e2cf5586f378c39dd29e5cab76572e7ee79be5202bd44781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59626455f5f4390185db784e427929571b14cc35a884aebd32be168534cc5bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6968e0c794a18d064e156ff89a02841615e9fa9b92530cf5423b12bd9d3e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e2bdc0a61a73b7f858f81a2fbba012c976cc3a8fedb0220fbfedd05b8c6310`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90ce71abc6a70cc7afeca652a04e1d5daea1c8c914ceacfec2f874f9c788d0c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24d7ecd19c0ad615a97273d461c9ee904d9dc7474dc31fe6e9de6cc05cc73a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `728f1b26fdfde9fe06951c299354f833a760eb1725a49ac3177b2c10025e1dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55822d0fcce350068d37214b4684eadcfe0013abb58b7bd322678ccfce0306cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bdc83e0069fa6f0a8c59be5ca9edfdcd38edeb17d036ffd9317c6bcc1a70b2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1407ce82e31349abd2576bdf16d38050d77b7dd75fcd748f9f683fd675d301b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091f1055204e522f52fa0b73d3974faca35dd22cd7d14a1a8e76ef832a482f2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70640d66137798ddd51ff1f9201aedb97281f596376c9e0222f13fddc3caa2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a340f01366d63be5cb68f3e52bbdd88987440c9ae978639892040cb58291cb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32abc2a8d4431701f30fa959660e6c2054677a37f3f2c8e64345dcac542c186d`.

Go 1.27.0 scans the inclusive midpoint and earlier cells, keeping positive signed 32-bit IDs and writing each minus one at the visible end. The original order is preserved in the compacted tail. The count argument does not affect the trace, and an empty visible slice panics before writing even with spare capacity. The full replay agreed on 87,308 inputs per declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Index/Suffixarray/MapLms.lean) · [Comparison](../../../difftest/index/suffixarray/map-lms/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/map-lms/review` passed six paired native and Lean fixtures and rejected six changed observations. The controls distinguish signed 32-bit truncation from 64-bit positivity, inclusion of the midpoint, singleton mutation, stable tail placement, an unused count, and the empty bounds fault. The scope covers valid backing geometry and sequential access. [Reviewer control](../../../difftest/index/suffixarray/map-lms/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model reads the midpoint inclusively, filters positive signed 32-bit IDs and decrements each retained value. The count parameter is unused, and an empty visible slice faults before writing. Six independent rows detected changed outcomes for midpoint, count and backing preservation. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 27,308 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d40240fb55d01e2ad6f173dc579c32c007c9461866d37f94770577e7d1f222e8`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

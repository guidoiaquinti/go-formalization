# Independent review of `time.Time.GobEncode`

**Verdict: FAITHFUL**

Reviewed author commit `b42b924` against pinned Go 1.27.0. A signed second offset selects version two and requires the final byte, including through GobEncode.

Pinned Go and Lean passed 2,048 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject ten incorrect observations. The decoder scope uses ordinary valid records and malformed headers. The Local fixture uses a fixed offset, and allocation growth capacity is outside scope.

Run the [reviewer control](../../../difftest/time/binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/binary-format/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/BinaryFormat.lean) · [Comparison](../../../difftest/time/binary-format/check.go)

Evidence SHA-256: `0599d9c8f943d0f1201eabf278e9c3e4fdede54e263602fad5dedc4de92fe79e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7015338f5b0add7826bdad97fec24d1f25534f1a4308bf7c9bbe73c92c8cd73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db5769035da9366fef12f8ab88fe310dddb2a19a735de541135274fe29f36a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23c2d5628714236c35d576982669e80f2cdb2d00045a503e21b6bacb27f63c00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80603e453c9aa89b13cf3c34085a5280956a8f325e9370aa7f2ffdc60880ed86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faaccc9e92ac20557438cc97240ab9a6cb86192830c1eca75c838fc17cd6c746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fff523ca26cd1ed727f643cedbe85b10f5564ad1f7b37ab4b7fd006d66a6677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `450a805d8ba4138271b3cf2bd7f9e8fd32c2cbd167b9ec772a05f39cc0af54c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d1fa8c1b9c67dbf2b4c9049c54cfe04e9f47af4f3ef0337ec1dff649add3a0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c1e2c3ad1a2bd675613e662e6bc8938360b423be4ff222420d3cd08fec4708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a558dd23d23890f720c216a23a083354016212e626086929d4a8f129c51e13e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e57164b583abbcfebfb3803840d7fab782edabdd4ff32ea4ca349ec131b37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `542972becc87ba43ec3a2abaaad53abcfd41be3deaa603055a4b09bc736cf5cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16704fa77de6600f896bb547cc9c79ba93c356009e34d4c5adefe0bd5cebe96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c4f94a667a55e8c29018dce36f7403c6fc0f6fdd4f86be1a083cb02c114722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89040e5d1c4c2498edc9b0550b40e28a858829671e27feb9199c01c7ce9c1890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29ad385e16fd053b3a73985be40aa3460b207562393b691d64ae5bdf6735b70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15ecb04817c4fde70d651e4bdde4520c376cc867945a3d23397fe68bd2f3fd8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9aa7bd38a87ea0c5d133547f22ad0741637568db3713705d91599a34dc4c4a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df74b5bc4a61fee839d56dcb75728a1fdde86767e4ec4876ae34f5040487713`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05612db6a8cb0d5e03c595e6887f6c602bb1afefac04aaafc8c0027f39b1836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a49dedeb569f88226c58909142af99ab5cfde3cdbbb500ce7a419eaef98c202`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper delegates to MarshalBinary. The shared control checks the same versioned bytes and rejected offsets for both encoding entry points. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,048 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9dfb57e443c2c7cd4c19358d69b0db597f2efae4ba40125775850ebc8779588f`.

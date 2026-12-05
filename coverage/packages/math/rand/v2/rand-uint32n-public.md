# Independent review of `math/rand/v2.Rand.Uint32N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `e1f230679db96de990bff3f08c66e136856875971e29247472b4394f6d2082f7`

## Independent review, 2026-11-28

The Go receiver rejects zero before promoting its uint32 bound and then returns the narrowed uniform result. Lean models the width-restricted bound and proves the no-draw zero case. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `28a543195961e2c3313867583074e12618f7d209738320aaf7931e1b738433d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f2bb8798c36170b94a2e268affc1928a092ef4a79c932c8a7cfaec346ab8768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a708ffbd52d04d7f37c21ee047a0b69dffe930773fe7408b4246a7c025a6c46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da91ec29327456bb103bd0bc82a4c04e36f9d6bc08db8a99a9d25c5d7489a6db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24bee7e4594d80b9cfae3d0f1e425ed8ad1e05a7b56a8fc41531a12795892e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0bb9bc5bf12c6b1373f24dca960f27c157cdbe07c0b216b1285c5a654d71454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8930cc035a18e9999c1578d79650204d179fa84e49b32605c70592382d69b485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273bb0ba97a703d3738c974a6707d25027d8a259a34ec4adf87e25a59842308d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec278ed35949c998e58d5f14a4cabacaca36390ce4464cd123da54e2be0cd05e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881b7f453d5b12c1da82bdb6462aa9224b5ca4377ba9845969df4f7008ed8b6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc7f7b4cea72ba946c2bbdf183d7ab932bfcf8e76fb440556c1bbe273b39c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e09da7013cca7373ba43497d6a8b7b5eed3208963641ff04626d9bc1059a20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59edb20d502ad0d308fce8d61b431756b15eb69de216663b0a6c857427d6f966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b41b90e94ef0f1995e9eef45f496536b7964d375cd8521c71725f93084509e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58435d5e8a2daf9de85d357c71fc16a6772d2bfc6e55aec725fd4d0c8d5ff1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5c1775ea7083aefa5f9970ab0521256caa161bf555c4f41592652e0079222db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9bfa5eb6b187dba58bdb7b6ea772de3696d4e0cd5c174cce0e36a6435b17a39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71f41d26bb9b0acc74e03751f7b501ac804fc8c7fb1824c826d0211b04a92c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9469fb0445fa3d0d7fb2b01e6bee6b5a015742aa462659ee29cc6bf7e9129595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7767172454d01b00b2dffe6052e06d9fb0b91a9c3c51eb04ce10cb833882d78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ca55b666b5b58e8887180e5dd97ad269d2b2bc04b37a0f65234246e9c921fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e378f2daddb1db870425048fd115db1227a73859df1446170cecee944cac73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f83872d668fa7477f7484cfc36e895a18a93c5ece2b7a76bd7742ff1175e663`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2838d4b345b15cb11561d12d107cd5ae9e7f0bc909f1484da0c5fe959796a7ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `597427aea54a90cca7bd9f59f3b7d23c44e6a923b0f2af7797519ba4df76fb93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c5f36a9ab49c60969913e7fc6b29bdc2a31cdc5039e2ac203ab3cf5a98e2267`.

Zero panics before a pull. A non-power-of-two bound checks the source’s complete word and retries below the threshold. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

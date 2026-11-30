# Independent review of `math/big.nat.bitLen`

**Verdict: FAITHFUL**

The source keeps the highest set bit of the top word while filling lower positions, then adds the width of the lower words. The control distinguishes an empty magnitude from a value present only in its second word.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `d8f3c82058214be5883f9891ea411d2b3fa8422e7ce07add31429995c34f7834`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `af7e04f89a5574e03a556f78ee892b9bf442c1290b0dc094a86ca4598a178e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c406120bfd5af6f9d8572dd339d60bd84b463cf1ce85b9759da6942d702262bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4db46e170fd289da13a983688fef612c866f7e34bbc543432b08064a4a1d080`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `881ba731580261215a99cf3f3cf5ec4994ea22620041c31dc450facf0b851af9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64c9dafd68e677b14f15a299e76e53df0c0f7211d9860da8ffe1e7064362cb02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815e75748401999e2cd761f5edd14a2b7a3fa97194fbf5deb9a478d4e903d333`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf0ff6f29772abc868979b1184c320d5b9c499f46802070b8cfacecf8234120`.

# Independent review of `math/big.nlz`

**Verdict: FAITHFUL**

The pinned wrapper counts leading zeros in the native word. The control covers both the all-zero word and a word with its highest bit set.

Pinned Go 1.27.0 and compiled Lean passed 63,068 shared fixtures on darwin/arm64, including 3,068 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed seven literal rows and rejected nine altered observations. The native bridge checks that storage is unchanged. The claim covers functional results for canonical magnitudes through four words. The native comparison calls isPow2 only for nonzero magnitudes. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/nat-bit-observers/review/main.go)

Run the control with `go run ./difftest/math/big/nat-bit-observers/review`.

Evidence SHA-256: `82fe82b26a5f8bf6329b35b9b5a117c739ea8d76a610f72ece3bfda77f4b81b0`

I independently replayed 3,068 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `1194f29f3c79f027a5988151c36b24d4fbf110fd846c60f9d44bc3cdc70997ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c86f4bb6347f5ddb27e74277b8d3913198d02737e76bd9b4cd21d5f2a31d92bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c96aa7223cb454f720ece4dbd8d75de89b9068209bf9a02c13f0aa5303cdf928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cbbbebef80b7ceab5813ed57900479d4d13fb50ba840014fb4263d9ba382725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a089b506a8e118f9dff148775a0b53fa8f72a38e4e50a85754c4ecbb9338d7de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32863b6460361f3498a8ef01d31874a11fd8943c3e3b6410b47f74581f6bc17b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e589e8f61d2db6fe83c71c234b44631dfa894e524dbb8f9070476584afd8d1`.

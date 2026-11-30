# Independent review of `net/netip.appendHex`

**Verdict: FAITHFUL**

Evidence SHA-256: `1d9173a4ed08cf38ad63b7821d60bd5b048f3ce13ca56c22ea74a943cc94153d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bd7c3ecd746a95b8a0b1c3f4829fc84195a691bbec2dae8071e5261f9734497`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdae0cc35ba1a1295eaf0c97885b8965c933e0313b06541cb6727d9f4df017fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b57d71ef65c2fa30e386e34907f822a79eee678fcd93e11e796e7d2dea650981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d53e4b6b7fc194655c2b28c52f3952dee29c8f0fe1c8326db2af253cb926496d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f27a44aab85b52bd8f422822e0095490ae673fd5b51e08207152e5163fe8399a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e97ce8fe33a7f3a5fb52a41812697e770dc6a59620266a86a47bbc4333bfcb5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ebd9f95ea9ddd30f5aab14c1ca4ddf8464ce3f0437ecec7fc9d10f47d055a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8746ace20c3358d645e79a4bba56fca897d7a764c9f79a53ed4f5bb941a5d81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77bec07b3560bea68934872abe8ee555e0db7633a8c65f11efef6055a2e5b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d31f282d9463ccb450c9b87e139f48da3798a33664319a84a3c412859c11f528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5ba4c52b1bde65566564eb79d2df2f7c67f7758ca615276df10b3a856617f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b8307589a0ba29fbc7dcdf0c3d18f76089c196d386498b138815ef624df6c5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78f2539ed6ce71a313de34fd5c6cfe0e898b2191711d6447f08aee2a1aa90328`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91de8922af0795850a7302f10d217c6c37076374fae725d3e51d6011a342ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff385f49c81fad01a87ed690b10aa672f11791b5da1899c3bd7012d04a3ad85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66ab27cf7d8f672c7c2e371bba97162028d74f826e516d8679ef7846646ede1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a589c05f137e77487d031ab87dd633f1c70d34069f083491aafc1c421234e77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2e7d3d19b4bccfc8b61c4884d3198e7d0c2a4c7341ee3f7ae3289c95f39a371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53afe7a6fd5d3c9fd469f8d369d82246b0017cb8de7dbc3f060e6359edede72a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e61c12411bec370989dcf88d9f818bce06796191b3a9e17f56473eca4d5cf27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20528bc2a0fe0a8721e161c481eb8a9e8b3c08908d7eea2c59a89e4663bf9b5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ad782fcc8e6f72eb9a6e02f78eb2904718c459821c0723df6696fcbfe747572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aabe74cf3848b14daf1404710d2777561b9eeb298265027310a0ba8f048dbb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e3960e926393795c77b4041e5bc882f85075dd224bf80381a35b7f220208b00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d1289c4ae039135178060005d946904d7061608a0944e5cdb54204b80ae07f`.

I checked evidence commit `d3b9e83` against Go 1.27.0 `net/netip/netip.go`. The hexadecimal helper gates leading digits at successive powers of sixteen and appends one lowercase digit at a time. Its abff witness writes a and b into old backing with two available bytes and detaches before either f. The model preserves raw digit contents and agrees on whether the returned slice aliases the original backing.

I ran `go run ./difftest/net/netip/text-digits` to replay 327,683 rows per declaration on pinned native darwin/arm64 and compiled Lean. The corpus exhausts every uint16 and spare capacity from zero through four, with the low byte used for decimal, plus three nil fixtures. Five independent literal fixtures also passed with `go run ./difftest/net/netip/text-digits/review`. They distinguish single-stage and digit-by-digit writes and check exact fit, zero prefix length, nonnil empty backing and nil backing. Allocator-dependent growth capacity and resource failures are outside scope. [Independent control](../../../../difftest/net/netip/text-digits/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source appends significant hexadecimal nibbles separately, including one digit for zero. Combining stages changed the old backing in the control. The differential replay agreed on 327,683 exhaustive numeric and buffer-capacity rows on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5a78b2efac1a4b4769ec630be84bc82d65c0b394dd1ee1dd35a6e571e44d6ebb`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

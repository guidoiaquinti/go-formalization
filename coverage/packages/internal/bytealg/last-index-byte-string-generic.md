# Independent review of `internal/bytealg.LastIndexByteString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/ByteIndex.lean) · [Comparison](../../../../difftest/internal/bytealg/byte-index/check.go)

Evidence SHA-256: `fae8084caca617070abf8daf609d7c8f0aab51a2dd902a5a959e517455749871`

## Independent review, 2026-11-28

The Go generic string scan is an indexed byte scan rather than rune iteration. Lean proves that the last reported byte matches with no larger matching index, and gives absence on precisely the nonmember case. The direct native comparison checks 3,587 boundaries and 60,000 samples. The oracle includes deliberate repeated bytes and malformed UTF-8. The shared mutant reverses first and last on five fixtures, and four controls distinguish absence.

The normalized package replay passed eight differential drivers and eight reviewer controls with Go 1.27.0 on darwin/arm64. Sample cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `7384e2e796f1b7d264d7e000206e3ccc2b03105c2237b8a37d12ca3ab6a60d00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9f3a9ec9684560b29f87d0dafecbf4f8ecef74baa486e4ac59cd0b62fceaa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2382e897067d708a84857b4c3d6bc79df00baa065d929393e384ab8e1581631`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `647bb8197fa4e1f0e5efb07e1e89d3c8894e98c258d575b0bad1a740353213f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05b158e6d84315ab248c7f5d2b08e65b08bff2120fe7ec11399487c2eeb4fd80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d80cacec78c40c53c913ed8a7ca77b8a1cb991a24540d128b9d67075a2a005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aee76dd1e873adc1f3ceee27e94566dfc69a53e82435748bab201b8a3b98160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba39890a77e59f6cf60a11725968f3635bcc98ad4322aaed1803ed127103e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13b3776bb88eb9b9027dc79502d70b3a8c447b9fbcc35d8de9c252827168870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c484eb6ac7ea2e838c5b93280ffdd5350906d92ef7e2478e79699c7a19da95e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bac7bd4f7ddd60c6328a5c68959e6852a9de68f968750882183585f2e6cdc09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0207b3b40e534f58e3d0bed1201c3fe8d34d42e996b7c12f59f096d051b23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8cd7c1943b883cd815d20dad1f2e057ca375785926513d06d91ce78c793cf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2357cde463939a7f102639fdbe4d0ef168ca7ad698e53e9c29a70f60f07ba5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff1f609d4268bb0b8a91cc3ce2f7fc638111c3987d0c75b0686eb895a53b1cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3442cac86d3402b529e1fa4a9cc3d5fd6ec9cabb72c3e007564fd57ba9ad9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f5bd28c66b502ab107098a29fda5d1c49a53d4bc493d0842b3e525a3b027c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a166329a65d63c787db6f5feef408cf1e8705a3ad67e6460a9a8e6cc9ca160`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf0c49c83c8330d0437e81946cfd15d2a785f9ca261ad75f2a9c1344269d9c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b017d60c43a7d95386247974c18f74b6d31d1a3328e4b8860fbb09299b9eed9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4025ceb510a8d60ce3b00179c7cb93ffece42ad846020bcbe4dde76132f16cd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c12c23d39771fb9ca6ba6d6077f1750e5afe76a80750aa7747cd28a1a954e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec166b684b18955dbda6e88f6b38456a1b2cddbdb7ec56dd92b3912fe8fe7d53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4dd1e8f63370fd236acedc27e59c0c1f9e8a6ba6ff2ad63788ee853e924d59b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c7d803413fb18871e51d4151dbae9c8556e751226fefcc67829ab2a93552c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76bab6077e0c959737055bca016eb6771e210646e1c0f7288251e5e673195349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29acc895dc1ea45290d0b6a16bc41a97962c9e938fb28ed4ce1d89c3a04ccaf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0272f47bfef81bb5323deb9c1ceb25167c10f23dedd2c74a37deeab6e7248629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67f62f9f26be2c643729ee206f90aa3059d0e7eddaa014aacee366ad805a38c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fd3591d0a23ef4f8236feb784bd8962fa4d154154032a6d1d249f24a3627402`.

Go 1.27.0 returns the last matching byte offset within the supplied string, or minus one if absent. The Go body in lastindexbyte_generic.go scans from len(s)-1 downward and indexes raw bytes, including those inside or outside valid UTF-8 sequences. The Lean result is characterized by a valid matching index and the absence of an earlier or later match as appropriate. The missing theorem is equivalent to target exclusion from the entire list.

The author comparison covered 3,587 boundaries and 60,000 samples using seeds 17, 2718 and 65537. The shared independent control passed ten literal cases against the pinned native declaration and Lean. It checks nil and nonnil empty slices, empty strings, repeated bytes, embedded NUL, malformed UTF-8, offsets inside valid UTF-8, misaligned bounded views with adjacent sentinel bytes, and vector boundaries through 257 bytes. Returning the opposite matching index would fail five cases. Returning zero on absence would fail four.

The claim covers the returned offset and absence. Instruction layout and native execution on other architectures remain outside the review.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.

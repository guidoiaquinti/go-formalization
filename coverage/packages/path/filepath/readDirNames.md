# Independent review of `path/filepath.readDirNames`

**Verdict: FAITHFUL**

## Current revalidation

The model sorts successful names by raw byte order, propagates open and read outcomes and suppresses close failure. Native fixtures check the ordinary directory outcomes. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `e011619bbe505e57a4de12cdc8757172ae5839083722e0321cd9a0e5adc4f043`

Previous evidence digest `32374c780e6e99c64042a76be2585e0b968a105d6eba8f92e2b16839dea81ce4`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `39040399eda7726a0c49fc0eb2e2e80f395c198ad8796ac109461dcb23b064fe`.

## Independent review, 2026-11-28

Go opens the directory, reads all names, closes the handle, and sorts the successful names by raw byte order. The model observes an open failure before read or close and ignores the close error after either read outcome. The pinned host comparison covers four actual filesystem fixtures, and the model differential covers 260 boundaries and 60,000 supplied filesystem cases using seeds 17, 2718 and 65537. The strengthened control passes five fixed model outcomes and four host fixtures. Skipping the sort fails two model outcomes and reporting the close error fails three.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `f588efa75e1768f54d201a6a7f307fef66bd83820a098779eca3bb790fd3249a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eade74d90ea3db2b11e2129b5eb05866261a9968b8594dd9788f2dae68cff5df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4baf7e97c682aabff4de69111e96dd8ff82dc4d759b342b6e1fd0a234b80166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96b0df1f1901d67c75aa3784c8d77d37f2c0bacc2c804ce37653b0f0a1c9e156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7adc2040d58a00824fdaf10cfeab5d97054cb8b955074e2ed613790fc5db9c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93377b203e6908857f6f7a3fa60a5ce2e98564875f47a12cf51a8e664e113f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bbc5d7415681ae4025397779a2929168590c809e947587314d61cb7bcdb6157`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f0862cdea3faffed5c3ef2dce5e377ac577c030ee619087d42889048ae21df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0031b827b8425e9961334bac13c7419b38c57288526681a96567f2345093ad1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff938a0a5aa11f0797d615480a435d3607f086240da9d99b32c3b48bab27d341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d27a5f661b74880d6b4277539975d124e8cdcc0bbc3d3c2e36fb5ec272fd6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61437c7c398bbcc3732f14a49d9af190d2cd613b9c85c2fc42c230d5cfd2fb87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6b0bd95833fd5247b22f28495b303a8733dda25eb8ff6178307a4a67646e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c46b8a62d7414fb384c509fc985b2cfb13d1c2d559b00e18da3734d5f5134ebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b61c2f5281de81c470c115a5085a4790704eb694750f397b9d98d52967b10ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8904998dcc03ec933e70d1836c475f32c53354aa079a44eeeab83e32fd63efc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f258c22a488e95c6fc46104c27c470c6fd8a9e5ac32a15fd5a50ca5b110903bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f79882af755ab1035b0a6fd41db4ebee7f749386dfafebea3916ad90e58d120a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc093d9d4f904ecd47c9cc72592929ccb59684548bda6baff67f16b048f2c20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d4eb4801b02c217aa51446dbb42199898199a05730805eac630f9b2bf330c56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d047a6c774d43ef65566123428f6e99a12823ddfeaa419cee5ccfebf15739009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d469b74e0879e9138cb3ae57eadeb7a19c793e9565bb343f0059ccaa55c70652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9d785132ed8180b3abf47826178b0fda8f50a9a3ae684377c3397690c577c87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62ad65769b5a10a68b219e70647376bf0f22181d8e9c22fbf5eaeb7f517fdd72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164020b64264caa9e579506ac2d2bc811d3b05a4c9b4797b41a27981fba5c706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9aa0a1f30442edf348a6a33f0dd0cf2ecb38b467f01460c857a77abddd7470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29ff91e688ec429a0bd4a78026314431284c01fd6c1f3dc375c8066e903f09ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5624ee6efb1fc8652594e493cbfa5a17f264d0f55c15d926a4676b723d19f3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1bcc46a71a48a78cf94d00c201dfe54c10f8972ce5e75a082885c5f8b0131a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8cebc5a97b6a970a57ea30da6ca066029815a8a81676596abe40450640e7b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5779d68e7aa7065a0cfe54969e1b4574278e03dff1b1cd497088a184c3006be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ebfe87fd34ced350a41ea0bcf13fd1c1182b1ab6ff7744767efbe3dda498a57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a0778a155492c3820706577904670aeac6a6a62819ddf7832d71aa3edc06f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea04c6dc0912fbb75bb107834b3bb83e6b28c9120a83519e0e8d3b8f41babfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8d35d7e1e00215df8bfacd979988f7f595c2792beae9f55577ec9761ce3f0d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb69f663a3cfc025dcc0240f33e699b05e9f18c04242e733bbb1ccc80f063640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4dbda853f8fb622c758037873346f144377d279fd246fdc58ffe0713c0eda4`.

Reviewed aeba703 against Go 1.27.0. Open failure returns immediately with nil names. Once open succeeds, the source calls Readdirnames with -1 and closes the handle before examining the read error. It preserves the read error and discards even partial names in that branch. Close errors do not change either a successful read or the read error. The successful path sorts by raw string byte order and retains duplicates in the supplied observation model.

The independent control checks five fixed model outcomes and reruns four native fixtures through the private Go method. The fixtures cover an empty directory, a directory populated with distinctly named entries, a missing path, and a regular file. The model rows distinguish close-error precedence, discarding partial results, empty success and byte-order sorting without deduplication. Returning the close error in the successful-read row or sorting case-insensitively in the mixed ASCII row would change the recorded output.

The author replay agreed on all 60,260 modeled cases, including 260 boundaries and 20,000 each under seeds 17, 2718 and 65537. The native fixtures exercise actual open and read outcomes. Injected close errors and arbitrary raw names are model-only; the replay serializes operation count while the model equations expose operation order.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/read-dir-names/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

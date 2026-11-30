# Independent review of `encoding/json.UnmarshalTypeError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `e8c3734eabc9cb462d2b7d1d670c8951a4da3774a27f44e6b3a08f13b2441490`

The final nonempty all-ASCII-digit field token suppresses the struct-field phrase. A trailing dot does not meet that condition. The controls also check type access before nested error formatting.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `b96d17d4fd247525477dcedefc1d799c18c37b62e6be3f02ff7773797fca7e58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f87ba82285441dcb3bfffb4e88036ad97c26e25d523a1a0477b2280a08dd5e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f646b7c9de36d0f868272892ddd3946fc45862fda6bdc0d2c428b32fe72d1b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b690d47192276422ff55c199498193cf6f1676a2be2639aef50988eb2bfdb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9eaac7d20e549dc5bb89ce0d2783010c0eff83634d5f043af2615042961ed7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18424dcdcdd205ebec8a3e2391360c7d2ed4fe0cf6181705478eaa949e055fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6079270db3669a8893363aa5fb56db9f090027526d2a3eb97502bf861bb5f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f26f896db7074c3313a9704a454e46fea6d17bfec5ed612f151a87f601f51378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea553f8ebf91d9fc8a69b76f460e47c32fc79e0c07bb1ca135132402e38d8626`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558f5478c2bafebdc45255e5774e274d55cb4a284eb65d950c5bba1b575748f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaf82b4946a990149049aab00adfb4d02e8f731894cc8832e39c797bd5f19fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4cb11d9f46aeaf4572378d40ebcf6cd784b76f6bf574e0f76e8c2664af78d1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4822ab132cd798ad76878c9e2d0a8aa7b24544d86f09fa5c68e06f4d553cc31f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c998113a4a38525998b285eb0fbbb2f2d7508444c2325f8670d0b759a84b0b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `967c1e805570225f9c610bb366513d6b4da410a9593f8adccbb6852e6e42b765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7482eebf6533895733371b1f863a758c3c459ae21429e3e2a5603e38c4296f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56bf421ace16b472d2b56449656c50dfd927161a2ea6ef5115a4ceddb54f763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee04be725e6a8d78feee223c6261faba2f11d459481b64c5c18b186e985dd097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48e64ee50ac0e2abd9981714754a5c311c6039721330ae90a8a4720d5d1b150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da269adb64554451913842a3d23a318c6779351f6f6293b803a6cc2242c03b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de73093117f0dfa70d11fbb195992e9d8bacf8aca8cb5d5d3aa1d4043d86749`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4756a1164e32073a696c7f18f72056c227ca38b5615b5c4a57b80d8080551512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `865ffadf40b9e990c102386f32b2f2cb65f1f6b0636c10d5aad7930c76c3d0f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90855b30a0be15ceafe18ae68eb8bd5d590b5f15aee6f62b3a6ad5d08acb9d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7f5962506db3636ad329de3d765b5959b9c7657e29702bfb15a032806b4ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `054a47f0c7d7cdd35994587310c851a1189f4556aa28a5391745e1e7fd4521ee`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method chooses whole-value or field context, with the numeric final component receiving the index form. The controls distinguish data.01 from data.1. and check preservation of the raw JSON description and nested text. Nil type precedes nested Error invocation.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)

# Independent review of `go/types.Union.Term`

**Verdict: FAITHFUL**

Reviewed author commit `a8d07c9` against pinned Go 1.27.0. The comparison detects negative and upper-bound panics. The native control also checks exact identities of distinct equal-valued terms. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,100 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject fifteen incorrect observations across the ten declarations. The scope covers the registered term type identities and spellings, ordinary union receivers, and deterministic callback prefixes.

Run the [reviewer control](../../../../difftest/go/types/union-terms/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/union-terms/review`.
Evidence SHA-256: `477733a9a8bf49985b89aa1a68fd1ccd589e1f2a4685fd7974dd01ac31427af2`

The current Go 1.27.0 darwin/arm64 replay passed 62,100 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed and rejected fifteen altered outcomes. Native checks cover constructor backing, identity, iterator restart and the exact nil sentinels in term formatting.

Previous fingerprint `927e4aecacde26a7a77dfc11406381519e8245a17acd82ffff092e306d7a3109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0adccd9647b09a5b3cf28ffef8566a29b2b3e16ac4e02c47e97fc349b289cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07f79e4f9e771ac6cc346d82a05be443942cf0ce246f263e0f769682e24bdd3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a817dfa5213e8bfde5da2bb206f8a366f02f585691fb4942b5569dffae09d5d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd42b562e1650528bd08de22222c7c9d06601979c137ac23fb6f841cd4bfed08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `733babde54efd6ce15eba6f76887cdc5b2b469b959c4e05747e1843cf9c89188`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2edb2287b567aa4152ead998f4e8f27274537ae032157f7d1dad9181aab71548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b9312519850a050f8d716932579a691fc56bde97b4fa93a70b45dc5c6b09ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd3f6de51ac406a2913454b306c24a93b4c29410e918cc29f12b5dc2f47bc7e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf1720b3ddb2a7db384fd7ffdfb1c5907dcda2808c23bb6879810313e6585837`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd37c42457b0e1f8d868afb4739bf58e7d599b0680cb525b2b239b54bb213217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93723eca9c0dc0c6a001c7584384846e968b842c553461cbb99b3188e2171b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58d32a1e7d4e64b4589d503da1112fd7c7e0ca8f6d3e6e2aff0c3fb99cff8958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb152240fbc9a243246b885673b885e55d45cf25ef138db967fa1fe24839f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e170bb1df05720190f566ff5ea5ca173eb270f6b3be39a876f999aedcd01212b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b84cdc708cb1fd4375fc2802709a1e8d0c099afae52c96f441689f2142eee890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c21efb1395449c537c90e8fd8158479b804d7a610ea296d8b8dd80f1f8c9451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c3473b25713c868379a2bcea3ef01775334a19f829678a2ee88b1ebce14d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b76cc54f0f702055d21d866854ed91fdbe5c65ebc810d77ca075e99ec33777a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443b9eda318c4b63351aaf234aba0a20ff583084d3284b13223d9a9604c8d458`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d39f7c284ae577748e771d9456e1946ee11bfcc9e90641a514ddc578d78f7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `874e1cb71f4c7e6aa2b8c0ad2543227e18bc484612df2ad89e92f3e7799cd32e`.

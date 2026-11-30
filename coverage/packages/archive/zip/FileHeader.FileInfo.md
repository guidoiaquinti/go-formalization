# Independent review of `archive/zip.FileHeader.FileInfo`

**Verdict: FAITHFUL**

Evidence SHA-256: `62b7df8801e6cbd07134558266ca67ec51a71fac6d092480c57a7a81a922db87`

The native control observes a FileInfo backed by the current FileHeader and sees subsequent metadata changes.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `99700ef96d5bc43ed1f6a003d0288c063036b99b3cf756e1387a86d953797c71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e7ec381360281dc557012ca06bbee272b4dee5c50e68f3c89de1f80778fa1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e56644b5690176cd150ad65d80098560b95cac51e1efeb3fc6e22195b917f68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b4537d96b95bca759a10b4c366fbdf160f27560e4c67c01ebeaa9234bd7b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dc8fe7d519353148d744166093b244e66b3fc2ff1cec2b45b55bb9d98f9b849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49aa7719e117976ac2cd30d5c5e7137c6301f9c9276be2449137e907ba101969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2cbf5324a4fe7899f963fd58b6693ec23668f5cf50c14868142abaed5ade37a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ea052b73d519d22974db7e0e111a67fdf13738c380a9cae06faaeb78964da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab0684448154659170a558014935e31f6dedcf74c96d8497a6f206c0b9c657d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f309160a700189c714444805bc003d38fc78daca40566d0b5fa53a633d5e803d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0563024ffdef7f4a98ce8c42e25ed71896a0f73ee703152e9a3f9b8011d28221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bfafc491f54a5a5513e466c92fbca3bb016fb715c2619f220b870b3d77967e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371d9e074d0ae2ffff89e5666f24322ec95790f70b65c3cd00ae5e50f341a7ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5892e2e3ec211bfff675a0933093224d7b6867e8f376cae4982a5c4db4e51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461f7a58d3385756af6228565b5146306046bcf9ae9291a02f024b9ad5a3b652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed330a91e575ac10abfcc562828ec8a8bc57f5f2918c053ba294af1e087d266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76b90f5057792ffc296ebeffe4fae27b83d7be9f6c745ace6cfb0bf0bd07dd76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87c5ff5a4e0df798ff6368b09b9b125d9259a97d7682392ef5deabe86e0d6442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab9abf1684b6c4fbbe709b2efb03372a851d26b2eb3fc35a855a07339f3f015c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fefbd539df57e16467e2829019ea9bab906b6292fbfb32a2ab4be26505993b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e07b6a77e0f7458edd4810fcc9ec9fa6d958e3cd62d0316505252d69aba7a89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a747e9721fce82704eb7d03392dc8adc609e1709a01f860fc129acba7292562f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dfeca095a041e7af308bf83195ca0bc4dd63f458cec902aa69615d54038c9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6844261de2e4cf688e0cc4856c0a08f7617832efe899a69979e607f3bc47d5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7672a18b41c456f17d4338d4ec261f9e8ee7c00a739c52dc6c03339d9419e92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a666be5030b00ac60905b6da8979fbe8d2fae85a9fafa57cc6399a995967e974`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. The adapter stores the original header pointer in a concrete value. Calling the method on a nil pointer still returns a concrete adapter. The native overlay independently checks the dynamic adapter type and its stored pointer.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,521 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

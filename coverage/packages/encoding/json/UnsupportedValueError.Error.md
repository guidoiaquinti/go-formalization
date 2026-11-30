# Independent review of `encoding/json.UnsupportedValueError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `b79bfa3a13400f116ac7231682720ed78cc27426ef438709a270c971d59835a3`

The method uses the stored Str bytes regardless of the reflect.Value. Substituting a rendered reflected integer fails the control.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `a50ce1a083daa4f628d84fb1abeeb973c22c0cf739f1f9a524ab5f17ab54e614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `435501b693e552795582e99061568c145aa842675af9a70a02f39ba34989617a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3644f7e8d73ef0059106a28dd565972a96517df76f8a35896bf83fecaecf523f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2722af10fba879a2ffb8e0a9cdc49e6a53279ff5345ae74bec26a37d5bdd478`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5e40fd579bea68864ad636c1eef5086ddf7b7811bba2f4d4873e7f3f6f830b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d12dc8277b8e0dfa70749cd91fd4bf7445985d1ab7a6467f99e8bb4a78c0de88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6e37636094270798cfb242178bbb4942645cdb03bca1af94321e3e5b5adbe4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7bb407d6ee375efbc51e8531a058b4a5a4525890e28cee9a97e838235532b27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186a7a0a6ace8eda09e521528e037567546e76004e1206b34c8757a7999d2c24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `994dd577f9dfd946878bbf619fabc3f68452093ec8f4067ddc44f66edd5f7e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `042ab64b82cad9b494de41ef82de6da65b9ed152377411466c3fe9d08cabf872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a360dbd896faa5e2c245fc02e57e22ec7f400838679b351a362a39019691dc64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a22a1681e1b5402122af94e6d081caf976aa1730c80eda3069528538c3d5c48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2abf70bc0969deb6dd508379d9ce0b42378c55d530a60ede58dc3b8d19e76e3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e320356005ffbd6a317f17425bb76f872c2afeaff6f47a720616c12d3467b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446ccba869a8269e40f357fb7d59923484df863fbb6e4dc019847452e008be8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `017ef070541d284a6157c45fbe622e154ccbcc177add07df1d7e88298e88ced0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0041a94c3aca16f3a89d3e6d46221a55b3de82f6e77e60756f22bd2e690d3ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64de5eef2d6dc6e1091d4dc38c7239a0398eb7f96b290aaa488adf6a01cd33b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1829c5c240d3672017a937b02a3dd1319c7447df20f99f88c50172345b101953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5adeb07f7c8ac18e5556285c59b3250136a2d4f595967aff271efd1b82d933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db4d4b007e126094b97700f67d2dbcc9b7086c12056db6057a0a32870e3df065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed53592a18ec284a7e3d69215f37682bebd1caf27ba06f078f65f118705efd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff41d157fe58d3ebd4158049eef3545e0569a625e05492db6518ae05b8e4830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533d713e321acb283955d64813b05cf2cc870a6b93b9e9018b8f2d2a68761f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f367c8a8c11f7798074e59cc2e8fad019f7e826238cb7356d63d50df39e142d`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method prefixes the stored diagnostic. The control shows that the reflect.Value is ignored and that raw bytes survive.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)

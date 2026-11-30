# Independent review of `archive/zip.msdosModeToFileMode`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:348`. Returns directory with 0777 or regular permissions 0666. Readonly clears all three write bits. The registered theorem checks that only those two attribute bits affect the result.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected retaining write permissions for readonly entries in 3 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `b861b0b169af46f211c5234e42bbe24a7e18daaff2da3beca739563974c45f19`

The converter chooses directory or regular-file defaults, then clears all write bits when DOS read-only is present.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `9f00ed909456f3cfb91a82db46208559d24bde6f76b0740856c5eb501bad3136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0fa6aff7d5443a9981db642a4117776344fe8658b59ede57f6b170078a6c1cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c02efe1b94f7a9c43f9785c960716cb5aeb915728986f691c55dab953f69accb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9059362a5529f560405a2d3af7b74205a05d24bf18d10a7c64d45590b70c42e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ad92529541846b529c6ac59e0431dcf8c05cc1e9ea3a774b1d097bac47b46d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53b317b3298a3c19c26b58f4fe5925fa3df3fc75ed32f853f5f7048a2474a2e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8005c2451b9aaa8d4a95aee604d6cb25ba17e270c6fa4380f1ab73e7b06d2c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272293836cb7d47d831bb2bb66f23130276726f17885d4f84df2b73af4d31162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `410ca8e7c93e3dde0e29ddd8c41d73457fc6ce95c2f7fb5dfd68075df19515af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecbfcdc7758eee2d5eeef74e106791571216f1dc2104c81133cf3e6b19a5e813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90871df0feab42ad1be3bf11850bc57ff1545a8813b08ded9fb8a6b10e9cebe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcc302e4024b72eec94f594ee08c8bd09c7a055dd585a89e98d1aebd4cdbde86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a252689b959ea91ee4b6d5e64f9820c2928fb11f04e235a55b293b100c88bc46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ca68122211654b3b0724449d98f9e0d7bd5cb0df3a0cda3d7bbbc1679574cb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17f86da43b5bc50bd08ccfc26774672fc2043491f3bac6140db85b4faf2ad02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0841a5a59e4617108a35cb00df0e4b60deda2d80f01181c40cbd0991290adf9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e4649bf11e8e28584cadd45b5617a5bf9f224fd29fd0dcce1492308a46d39c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae10193726942dc26b7dc3b615eaf9709a8efaab173fb9d840b95ddc573696b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c16cf914e8a793eb5c73390f2c864447f894b9a70885b01a21ad7609d0f0fbc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14596bece8050c4c77c4fb152213031ea22f5a97f96bf1be58e2c3ef4eb6533d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebf7b589a247fd59b413561cffe718d65bee453923f4adcaad211aae647546e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2240cd0340b41a93e499d6b1e982975b1ede3e577de3aeeb2232385da6c3f081`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc1926ee8b8898e3fd3843c3e0c9281ade915314ef000094411f6c049ab13d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ac2240f16233e87717825b30cb270644e4fe2c3bd88deff159ed86f2c7b23d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dba6c4fc47fc79a7ac75433519378429e9bc65f77d83a2afd8099a910eed029`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeabf4f62cf4557d9d91eb785b189a760faadf243c4103d26071161e7a135d93`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

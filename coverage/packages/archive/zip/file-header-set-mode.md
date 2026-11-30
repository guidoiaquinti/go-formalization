# Independent review of `archive/zip.FileHeader.SetMode`

**Verdict: FAITHFUL**

Reviewed author commit `1578735` against Go 1.27.0 `src/archive/zip/struct.go:331`. Creator becomes Unix while preserving the low version byte. The external attributes are replaced. The DOS directory bit uses the input Dir bit even when the Unix type combination falls back to regular. DOS readonly depends on the owner-write bit. The native overlay also checks the unchanged populated header fields.

The pinned native and Lean replay matched 139,264 fixed rows and 60,000 seeded rows at seeds 17, 2718 and 65537. Four independent literal rows also matched both implementations. The control rejected clearing the low version byte in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/file-mode/review` after building `godiff-zip-file-mode`.

Header methods cover nonnil receivers and the metadata fields described by the claim. The comparisons exercise metadata values without archive I/O.

Evidence SHA-256: `da6d57bf276bec0bcef20be8d997129ea9b964327f9a6ef0f52856ba00db6a79`

The setter preserves the creator low byte, sets the UNIX origin and replaces external attributes, adding DOS directory and read-only bits from the supplied mode.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 199,264 rows using seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [2, 4, 2, 3, 1, 1].

Previous fingerprint `0b42955f6a24b1d28c0bee4583be72f4757d2904e85d437fa0e5017634cb2b37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fdc99470f8ca1d43ccd19f9e7709ab92b417d622a45473c172efff885d9d2ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `894ca2ad838ae390f9107c60d65fc01f36be7f917e7318b4c96ece31f0e70608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `404b24d5c094cb8eee653ba42354cf6384f75b70876018296047ce034137e243`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe23a48a0b6392b8ef26569b5a56c81ccf5e498c46b987eca94e4e8188728218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32caccfaef17725a0ed6ee925f362aa02d51cdbf637ed16779dad05868c7660a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f27eca51a8f57fe0607b725dd6f5305d2dcc11c43af21ccb9c0634245ec9ca3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d66be01c3cab76bb3d8c356c963b1bcd4b33f1c1410956bdc155d8924fe48500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0338127f79eac7b498ab9b81a211878e7dd9a38c79eda8b096f0ae65a3f38149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `561f99cb69d5e706e199ffc63781b97953d9ea48cbfb837d4eee5030f33171ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1af6d27b35c2ec5fc6eea48ad3f24de70c44ce2088b73e5e5a1cb536e372e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f63e5d4dde07aa56be02f9b282aa000b14dff2ac12a6866c3d882246a1a6ebc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f73997eef88dbb416dfee59df2414f866e0ca8e21c47c9fd05be4fe213d354ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc9aeb9a77a077b4b36ca8a8aa140a93637a13c6eb4fb857ee579d62f5e18b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76f72fb1a09079dd5b99803d9ccc7621ffaf3fb7f5dbd976e8a21d1741ddc46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f3ea43eb99697150edfab56ce3d664bd04413c639823bf388a5c20784ce62ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `100b1745efc7398a01092f9287f7eb10643272115fe7bf1f8badc0dfde85c5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86eae04363e5816ce71bae6cf3198d72ca94281815d7e21ad1f210eb84d367f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79cb32101679eb77ecda5e883cff78eddd144dd55abc98aba1f6ed5aef324f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc762131a8b7f3fafa89262343ed7ee9965172f96339e04377908a701f3783b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e7e23c3ede56676d3174481838233022eb01fc5a1e225093901575ec2dcdb38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99db482742af1eeabbf28602112a2a6cdfba30dc85d8bd0267ebc8d12c3f512`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f6c885f4161cbc4bbcbd1930e798ed06ab88896067dbc5d2225aea4afd8c222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e5011b7a02210f93384b7ae1f0a820728ee9489bdb69d79d0592954981a507c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea7ea0caf47077163f002e1f81efed470132ec5aa2533efce05f691e7b1b3705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `693e938325614ee5a8dee6004b80d28ae474a3b1458f1e1721b559a7842e13fa`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

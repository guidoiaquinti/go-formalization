# Independent review of `math/big.Rat.SetUint64`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The maximum unsigned word remains a positive numerator with denominator one.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `3abb855403a99ae318439dd314e6337874cfc25270c44d77e27a6059371ffa6c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ecf5ab3eff652a7d861e240bb795dbc053382b94a6cb635bb1e8d976efc9e132`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fbf538621dbc84436ce380f070d5e0cc7191d6cf6e1295af7ccd40f33a0da3ef`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `76642a58bef136785cbb584cea0b20a51a7238398a31c32193a2787122f6af62`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `a2bfcace252f8aee78f1ae6c9154ac6e95c045e19197f219f586f7a34a85ba59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97b12c4f3d3b15b9d1117a892712239f4b498cc3d916b549a0df6cea28496ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a9074b1cc8b6b72a61fc4894feb28b862173592ef3dd8a655901cea2321620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `772595df7d2db872f75ca9676459dfbaede01a3ab9279d77f095243424aa36a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad407b84928b91f2f77466fe05bf52157f2bb4ef1d85954ea9a59303d7eb937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a2b91dd013a3cb68e02ee808915ddb66b163a80773902fe9f6288fc359d8c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87b6e1065927263d518bb45373c970b584ece2833f96d0e806877becebdd8775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39e2ce28b122cf92cbc0b1b85a5e6d141a075944637213b36cfddd0c291b041`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f19f8567dba04257ee468878cdfb83e37c1afa9354666d41497c042f193ff02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb1e21afe9362807b8b8c689b8f53603e5371778b26601b6a7235a64954be14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e829ddaa04cf86c5acb6435124a7d950565291d218a1cba6ef85d582e237a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df39512d2af7fa9934c241023c19edc5e8e283f21a9cdb8093a70b7d5995e632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b97b9d1b359b70703a184740e40ed7bf34e76b613a3d3401f0dbeac1edd74e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2e1455c37aa5a9473b1ada353c4c4c16031b6b715d0a5e6a7a5ba75ee1e1e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b21769ccf77eb425a3d5172d8746f731d77a859f0df2e8f868f858ed675de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e4818c7832d85dcf58f3f9798d0929be5acedd57514e921423d8b9726e64329`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c3ce0691e53e1c3d54133135a48cdedb12a21c2b4109634689a3469cee3119c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0406f0c2ed53471ce3132d3757b50539d105a13c2250c3f096c0f70a1d6d41b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `541fa950203378c26f5409b1f9acbfa50dc6a195c037dbdc4ed5fd4effe9d103`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f8f3812ec4c0c1cdf9b395b81c947d47a89feb54b6b6e81f5e49053345d4525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661a328607acc2ed34703778887501856f4475a5f8b626d4735ae9c0f975424f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0819d56b8c11bb45d631ed3db2d7bcda1083cd7ab8e7a00f23b1abaac02a6479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185351363a3068297dfbb0360034fec02c69ad3f835236591c9fe01368c421be`.

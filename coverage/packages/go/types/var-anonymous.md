# Independent review of `go/types.Var.Anonymous`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Reads the embedded flag, including synthetic instances whose kind is unrelated to the flag. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected always returning false in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `70dbdd3a169c297693b2072aaf2107f8b5295fba05225caa4ab0c281e22d1d2f`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `27ce5536535fdfc38939e76401eede6539525373f7f75bd6373c1aab045bddf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8108af4f168ed1f534c8e1e47836ff30ee4deebc49d4a42f292f99a203ced6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2e1b1c5887666e35a7860c58cb624fc9a560bd78715c0f4ec6a84cafb03e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5383b1cf287319c61bd0a509013cf674248ceaddba491dac329c01ac7be11f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4081b2fe6556cba61a78673b898e14b96a7608f4bdc7ea6d71276c7caf471dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093b6b095ec57680fa0b24a8dce9fb6c488717263c6932798ab49d37d71f0431`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `675ec052946c6ba31f94c79228b2c7490e7f44bb472837d5fc6aaa627b7105b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cf90bddf42bbd19d270e18363b86c23f793ad243fe1daf3b1f5c4caf483bab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031d103c3c696daa3976091502903debdfddea051e98c41ebf10b44f8041a216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe9964c71649f0e7021e358db35e4b6d62864fc7507a78d1ca7ab999731d0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab9efa3f630a3707502c804f114c18e01816ffb7f684142a6ac957c6d747d2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a05eec8a9a3bb6299acc81ea83153aa2ea55fa0b9855483d0ba50ceac8e89e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c80118571bd4244501e9bd9d691316586451620d3bb7c3232d6cc2e136e5475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13159b0b8eff57ebf3f60984914734239b97fcb83d4fafa0e61441f4b25ca936`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07483020232bcb1ef7e51a7e6f497a05fefff0446e802813f3e0bda0238b95a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c05fb443fa1729efb2f6ddbaea7b495163780dd884715eda6981b0f22f199ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b25de88343be9796967d81b2b65af21e5ea547fdef140ec0917cf1b09ebb3c03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0206fe340435bab312959649c013e2e9d58c7f9b7e3af9d8e0f3de01d1ca546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3796e230bc4f2feefa3c56b82501fffe9e1c027c5a6ba2657bea15af62d6225d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef691ce625f39f2350918a680d6c04fd9a37ddb1ea4b9a144cefbf02dc077b28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69aad00026511b5d593314aadc3fff6df35de27874f613016445fa7e25dc1822`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de50594bed95ecb49602cd1fa9fef67c0b253460ff1e6a26b81d2659b42a52e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88be842bd3f13f0bf25c168d647e73d14fcb2b2e04c232702497bdc5b92a2390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea5ef2d3a02bdfbcd6da44fdf905b3ffc2eba127bd30625c886676889d7ae871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c6b0cb56072686373f5ca441a71961b3aa69ec15c1a3b305404adca812f5f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a0ea485f1d8b957d70b05aeca3c62e7712d5084f92bf8872465c88c814f66bf`.

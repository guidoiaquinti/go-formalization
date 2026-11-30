# Independent review of `cmd/compile/internal/ssagen.blockHeap.Len`

**Verdict: FAITHFUL**

Length counts visible pointers, including zero even with spare backing. Counting capacity changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 564 fixed and 60,000 sampled cases with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all five registered theorem pairs. Six independently derived literal fixtures passed against pinned Go and Lean. A temporary fault build failed as described above, and the restored driver passed again.

Scope is ordinary initialized in-memory block heaps with four signed depth entries and valid indices. Native checks exact pointer identity and retained backing; Lean tracks opaque identities and the reuse predicate. Capacity after growth and compiler graph construction are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ssagen/block-heap/review
```
Evidence SHA-256: `8b4a860368abf6593b12b5af2a872ab203af656f4ea5cedff1a5b71ba262f492`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0ba7854999fb253fc1f13623e396767115c1e81c9225c5c0b59e203af39b60cf`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c2a5b9d29a6b594b44b3693563f75665303edbea30ea1bb53e35ee8ece24c83`.

I independently replayed 564 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `0498584f06f6a278964d393345d51288e285dd314a21c409159699f9ef448787`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87967b5416736f02b8b282b87d583fe013f94aacdbcbb6621e1fe6a1da7439ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8251932b53ec6dec7fafe723d8f1429fff89d9dc0cec9ca771822a597cdd849`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7fa6219b9ac44c9a2888192a48a4aeca97c73e2d43f9a03f6622a43addd86dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfdc341228ffa0f644ffa1572982f216e42c8b79558151f7d6ecc60a19a907a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8291738a329ded156974c5a7d223b4dd4a27f6364d012e3996cb9f5e90db870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7330d0ca32ae3c019f908df3e886cfa09265007d257d4b4716d01871270c9721`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `570ba6235b0adc5c7cd96066016f907657e6a2db39ff53e43cc1e91b9ed2e887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbc9fd7eb0d8405833cf603c523b190e422559fe036e351dc03abca99c30b8be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b897bf3e63adb336b245107c906206cfbe310571cbcf4f52fd9d51e251e80479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84852db37a6b0388cc7a1d8fd3fb57912f4873b6fc5cf7af75f06028f6722f38`.

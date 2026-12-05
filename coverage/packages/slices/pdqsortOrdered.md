# Independent review of `slices.pdqsortOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Pdqsort.lean) · [Comparison](../../../difftest/slices/pdqsort/check.go)

Evidence SHA-256: `186ec4048196015b4f44d5f1432aa006cb840a63fc3ee8098c143cbf9edc1ea4`

## Independent review, 2026-11-28

The source uses insertion for short spans before testing the zero limit, and reverses a decreasing range while reflecting the pivot index. The control distinguishes skipping reversal. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `2977eecc46d9110a82da0dafc214d0d90d3e5f184641d23a98736ecefa6566ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85e2173dc168076008701bc5d5dca80c1a9f25edf04bc1c366d15ee8b8a8ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed38754f7d899a5aa8542b1a91bc2c3a2c785e82f8a68840cbdc38a4c56c65c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `674f99f286b4ca6fd8c99152e7dcab59cbcaee287edcc8c322510a1f1be11df1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b5e46922199a91d722ed6b49568622c5738980fa682e40d9ff7b66992330b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e06e3604e014d8359553265bc697e92e285bdf0eae136c3a9409d66b74ec3b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e30a41e34df0d9358982afd43ee039c324f130f83b4c8c75f1fbd7b72f7356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a056e1693657184bbaad5463d58f5c298deed33380a48643245548615af0c232`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9682b0036faea1d86dd2713e5a8809ad8c044b856e6bb793ad896e90ff6985e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `464964111179d899e864e143887faa6f9e9bfe643b458e76b5329da8424e2e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c1a4bb92feac21a5fe4c40f4591f030e05c6c88ad6d2bd504b5f2ae747b422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45c29b0f52f26a317cfd2040aca520f7235c6e87714b522ac557fbdcab0e1f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ded13a25b5eb377473f00aa0c686643fdfe19d2355d4020aea670fdc0e6c947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7e93c856cb3cbe545b5a78899f5cc9b74960d7ca4520fcddaeb22fc6655242f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b755c24203c8dfc8b87ace8dbf52f501c42e197cc39919548d1bf6f2577aa00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `693d00da4df1047f3703aa2886bd835eb6e3ed228573868c492ebb48781e949a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf71258dd5f61ba257070501431d69597e68e8d0d06f8c282c977a29f8d4ff78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77fdf95e7f2a88900e579b4238c217663afbb7b79497efc9aa10eb6f12e45a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd27b882b8242d2ea3b384629890e447f1349455aa14d1f54bcfe038825decbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f6890525ccbd7cd0fdb1315ac4171b1d40f69e49124fce80deb8ae6f3775e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dea6cc183f610eb2e46d61f89662862d06b72158e32916ee05b8c9189e6c777a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac9ea289360f83d378886279addc7574a82dfb5e8d0dc5e6101f7bb47d253609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb2a2a16ef367e917357f663cde0657204fe5ae04edad97a370f7f45afdbb878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5f05a12550fa155d5b375fa0c06a374ef783101fd4c3f90b4520ac6c3834005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba92b6fd7209e10b730b3bee95c2df7e24ce47efc70351b5d59bf2b7de83dbf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c591e9ffc950028cf4297712a9fe238200c7f2c12b2f3a760abb63967f3bd2f`.

I checked evidence commit `c759924` against the private Go 1.27.0 source. The model checks the insertion limit before the heap fallback, decrements the limit at an unbalanced iteration, and uses the pinned pivot, optional reversal and partial repair, and predecessor-conditioned equal partition. It resets both optimization flags in each recursive call and carries the correct balance and partition flags into the larger tail range. A valid partition removes at least one element along any recursive path, which justifies the model's fuel. The comparator variant carries one global callback trace into subcalls and preserves committed mutations if a comparison panics.

I ran `go run ./difftest/slices/pdqsort` and reproduced 38,016 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go and compiled Lean. The native check also asserts full multiset preservation, exact suffix, and sorted output and prefix preservation where the predecessor invariant applies. Five independent literal fixtures passed with `go run ./difftest/slices/pdqsort/review`. They distinguish insertion before fallback at length twelve, zero-limit heap dispatch at length thirteen, and reversal before the first post-ninther comparison at length fifty. The last fixture panics at callback 12 and observes the completed reversal plus the pre-panic trace. [Independent control](../../../difftest/slices/pdqsort/review/main.go)

The native replay is darwin/arm64 with int64 backing, valid ranges, representable index arithmetic and fixed non-mutating comparator scripts. Invalid bounds, arbitrary callback mutation and concurrent access are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

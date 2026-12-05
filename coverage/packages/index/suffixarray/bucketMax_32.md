# Independent review of `index/suffixarray.bucketMax_32`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem proves the per-cell prefix sum and preserves untouched cells, including partial output on a bounds failure. Interchanging inclusive and exclusive sums failed the shared prefix theorem.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned same-package private Go overlay. An independent histogram and unsigned cumulative oracle checks full backing, partial panic writes, selected capacity and frequency output alias. 2,908 boundaries and 60,000 samples per declaration at 17, 2718 and 65537.

Valid slice geometry and finite feasible arrays. The frequency and bucket slices are disjoint when frequency is nonnil. Nil frequency uses the bucket itself. Includes cached values, short views, invalid integer symbols, signed counter wrap, and the bounds panic class. Arbitrary overlapping nonnil inputs and concurrent writes are outside scope.

## Prior review history

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Buckets.lean) · [Comparison](../../../../difftest/index/suffixarray/buckets/check.go)

Evidence SHA-256: `4d820e90a607df59a9f13221ce6d04ef8ddf9592f618c70146b99a7fc019ba3c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e69950d8a2886394f8d9e64a790d429c33df46aefa902d1744c361e3994e3d07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c61112a250e742fa21f24ca29362f61c730696d405f8a2ff5755c941c8c781`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1774975f6c1388ce3958bdcfbc9042dd66bdc3bfae9b44fd24a2eba56cfe3600`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4613870064e9445d7db396224c16dfe5a941467b926a6d5b54c7e615da3c2851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201d11684c2349bed4e293831e1922687886326c48784edfb7e852946babd7fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037aad9a07a32ae7766c13d8875e8826e289afb2b4a764a808837703191ed2f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d643a8f7ec42eb89f2311373a013fa5011933a95a0ae2f5254f9aa7a5f5a57f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c075fbe21b08272ed455d205caee11467269ad75a53cc994aaa33aef453bb91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c487b0c124ad1af7942c2f58f45a3675fa9fa86b033ddfc2e8150f3607c3a56e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a20c68694ddb81380d0e66294505694fc31bde0ab70b3e0f46527518820ca01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16d1cd0178d49e75c86e953a7a5186dc2136f1449667e7775c503f7c7c4f04ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80bbd4df05d5a33cdabdffbd881258493ebfeeb8c34ab9ed2a54cfcc1add52a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f6a5ea5ef3361bbf2ff38df6952d2a507a8f11a06ef10a23d15f48c16c03d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37e0ea41454b1bbc7c11d3b58edeb13c0c4d8e8f21d8a9c3c883bbbbacde2ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d804cc2a5326ebc19bbdd2186a506de28a79c971cf9e17522c91373b2ca73d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98e4d2b327ad0cf10eb9fed1918152ce9a512257bf9d3e9b0609e9ea328afd07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6615fc3f9ab5e20202f7c0dafe0e7b4f51ffa0078d522911068cddc28ddea40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7b75bacc65075910f11e765a9c5a56abfb50e1d5d519e1218bcf55ef1710564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daf714e1632ed6d3e66c536f46ef338e7e2051efa06aa148a36185c621022c66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ef3d092516be88963d90819af2c9445acafc8ef9ae838b1fa97e22f33df5ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8526c9b2515a9ad41d62b520d2494c1e4349fdd89ab743b51b3aa1937d564e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e88798c34b4c1c5ffb2d439da964ddeb0ad4f26c1ff33cf031c847440021686c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6893bcef9b7a186423b11f6563675705f90ded854234a7cf3b4fcdb840c4e820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9a7b40d71a42823b434010bf93f7a3a995955966dcadbdf1c4ca2ceab5db465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8768fe2121ba0ca7ef62af6eca3e9b3d71bbac2f9aa0e968a04ae447a7de61dc`.

I checked the pinned Go 1.27.0 declaration and the compiled Lean observation against the native private call. The helper obtains the counts, adds each slot to a fixed-width prefix total and writes that total. Signed overflow uses the native counter width. Byte variants extend the slice to the fixed 256-symbol alphabet. Integer variants use the retained view length.

I ran `go run ./difftest/index/suffixarray/buckets/review` on darwin/arm64. Eight independent literal rows across all four profiles passed. The rows distinguish using a cached count table, separate alias and nonalias behavior, preserving completed counts on a bounds panic, the inclusive and exclusive prefix totals, and modular accumulation for both widths. The author comparison covers 2,908 fixed rows and 60,000 seeded rows per declaration at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/index/suffixarray/buckets/review/main.go)

Scope covers sequential access and disjoint frequency and bucket allocations, or a nil frequency input. The model observes returned views and retained backing. Arbitrarily overlapping nonnil buffers are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The 32-bit bucket model writes the inclusive prefix sum after selecting the cached or recomputed counts. The review exercises the nil-frequency alias case and native fixed-width prefix arithmetic, including boundaries at the largest positive counter. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,908 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ae6d8df31d2093ccd8cec1ed2a8a8c5f4a72069e49a76d260fd41bf84d0e100d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

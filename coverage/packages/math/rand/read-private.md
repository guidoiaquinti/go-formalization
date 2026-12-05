# Independent review of `math/rand.read`

**Verdict: FAITHFUL**

Evidence SHA-256: `c7975f29d0620d2e023fb0d0ea4ec69df6c642a9449f7acee18a818d441010ff`

The pinned helper reads the saved word and count into locals and commits the cursor only after filling the destination. Source refills happen immediately. The general theorems characterize successful writeback, prior destination writes and source effects on panic, signed pending bytes, and exact refill dispatch.

The scoped comparison passed 60,012 profiles on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0. The independent native control checked two callback calls and eight completed writes before panic, signed pending data, and nil saved pointers with an empty destination. It distinguished early cursor commit and rollback-on-panic mutations. Invalid saved counts, arbitrary callback mutation, aliasing and concurrency are outside scope.

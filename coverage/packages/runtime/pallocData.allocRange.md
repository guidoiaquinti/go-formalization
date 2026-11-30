# Independent review of `runtime.pallocData.allocRange`

**Verdict: FAITHFUL**

Evidence SHA-256: `864ad8cbd9748945ff6e834c7e78820f4df04caf68ef83ecd4e98b996642bdc0`

Independent page-wise fixtures check simultaneous allocation and scavenge clearing on exactly the requested interval, retaining both old patterns outside it. They cover the first and last pages, a 63/64 crossing, nonaligned and aligned multiword intervals, and the whole chunk.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 60,576 rows, including 576 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent native and Lean page-wise rows rejected seven altered observations.

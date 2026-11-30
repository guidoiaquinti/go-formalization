# Independent review of `runtime.scavChunkData.free`

**Verdict: FAITHFUL**

Evidence SHA-256: `e8a48afa74741eb834b8cf0f17cda4b68099b2e4400c3bcd52f894297f1742d9`

Freeing zero pages still marks the chunk nonempty. On generation rollover the saved occupancy is the pre-free count. The independent subprocess rejects freeing more than the occupied count.

The pinned Go 1.27.0 darwin/arm64 overlay and Lean comparison passed 61,472 rows, including 1,472 boundaries and 60,000 sampled rows at seeds 17, 2718 and 65537. Ten independent rows include two fatal subprocesses and reject ten altered observations.

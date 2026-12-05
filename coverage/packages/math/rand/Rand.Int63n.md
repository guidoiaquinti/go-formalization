# Independent review of `math/rand.Rand.Int63n`

**Verdict: HOLLOW**

The pinned source checks the signed bound before calling the source, masks a single word for powers of two, and otherwise retries when the word exceeds the largest accepted value 9223372036854775805 for bound three. The model keeps that inclusive comparison and tracks pull count, including an exhausted script. The range theorem covers positive results and the invalid-bound theorem proves that no draw is attempted. For the 31-bit path the native source fixture supplies the requested word through the high bits of an Int63 reply.

On Go 1.27.0 darwin/arm64 the exact shared comparison covered 51,009 scripts per declaration including 17,000 each from PCG seeds (17,0), (103,0), and (2027,0). The independent control uses five scripts per width. These check invalid bounds, the power-of-two mask, immediate acceptance at the cutoff, two consecutive rejections, and propagation of a distinct source exhaustion panic. Replacing the inclusive comparison with a strict one causes an extra draw at the cutoff and the Lean kernel refutes both rejection-boundary theorems.

Run `make diff TARGET=math/rand PACKAGE=math/rand SYMBOL=Rand.Int63n` and `go run ./coverage/packages/math/rand/controls/Bounded`. The claim covers lawful scripted words and finite observed pulls. Statistical quality, generator state evolution, and concurrency remain outside scope.

Independent replay on Go 1.27.0, darwin/arm64 passed all five registered comparisons and five controls. The registered theorems establish invalid-bound behavior, a returned value in range, and one concrete rejection. They do not determine the returned value or draw count at arbitrary power-of-two bounds or cutoff ties, nor specify exhaustion for arbitrary scripts.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `471308f5f3ac4bed3604ed2415db175cf6bd65222363d1f28fc30f227bce7b0e`

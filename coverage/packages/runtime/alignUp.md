# Independent review of `runtime.alignUp`

**Verdict: FAITHFUL**

Evidence SHA-256: `ed4caaf1fb0137360f8e0d6f3ad5461bc5c0d728c7f254d8f4dae57fb96ff9d5`

The arithmetic follows the source at native uintptr width, including wraparound before the AND-NOT mask. A non-power-of-two alignment is outside the documented helper precondition, and the sampled claim records its pinned bit-level result. The fixed controls reject arithmetic ceiling alignment on three cases, including the 32-bit overflow and both non-power-of-two inputs.

The control passed eight fixed Lean rows split across both widths and four pinned native 64-bit calls. The differential passed 60,528 Lean cases at width 32 and 60,912 at width 64. All 60,912 width-64 cases also passed native Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537.

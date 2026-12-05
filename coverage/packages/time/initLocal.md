# Independent review of `time.initLocal`

**Verdict: FAITHFUL**

The pinned Unix source distinguishes an unset TZ from an empty or explicit UTC value, strips one leading colon, and chooses its lookup path before applying the result. A failed lookup preserves the existing offset state while changing the name to UTC. The control checks relative search precedence with two different offsets, fallback after a malformed first zone, an absolute file, the double-colon case, and explicit UTC bypass even with a readable file called UTC. When the host zone file can be parsed, two additional controls distinguish the Local name for the unset and explicit /etc/localtime cases. The Lean model takes backend success and offset as inputs, and the native fixture exercises path selection.

Pinned Go 1.27.0 and compiled Lean matched 57 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine literal controls passed on this host and rejected nine altered receipts. The three registered theorems passed the scoped kernel audit. Concurrency and zone parser internals are outside the reviewed scope.

Run the [review control](../../../difftest/time/init-local/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/init-local/review`.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/InitLocal.lean) · [Comparison](../../../difftest/time/init-local/check.go)

Evidence SHA-256: `37c293d26dae6d1f9bf22d29b91371c67e7c20f9ffc574f503f32dd7510a1297`

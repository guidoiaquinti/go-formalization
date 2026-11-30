# Independent review of `time.initLocal`

**Verdict: FAITHFUL**

The pinned Unix source distinguishes an unset TZ from an empty or explicit UTC value, strips one leading colon, and chooses its lookup path before applying the result. A failed lookup preserves the existing offset state while changing the name to UTC. The control checks relative search precedence with two different offsets, fallback after a malformed first zone, an absolute file, the double-colon case, and explicit UTC bypass even with a readable file called UTC. When the host zone file can be parsed, two additional controls distinguish the Local name for the unset and explicit /etc/localtime cases. The Lean model takes backend success and offset as inputs, and the native fixture exercises path selection.

Pinned Go 1.27.0 and compiled Lean matched 57 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine literal controls passed on this host and rejected nine altered receipts. The three registered theorems passed the scoped kernel audit. Concurrency and zone parser internals are outside the reviewed scope.

Run the [review control](../../../difftest/time/init-local/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/init-local/review`.

Evidence SHA-256: `fa36b22b6e7dc657c2ad7b554069aadd309656c2da1635a7e3492a7f0a959c86`

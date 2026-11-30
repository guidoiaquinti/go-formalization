# Independent review of `archive/zip.init@register.go:109`

**Verdict: FAITHFUL**

Evidence SHA-256: `abc0149c431ccb0e9a2e02d870d92d124240bc3d8ff965f769f6c981e67032b5`

A fresh pinned Go subprocess observes the package initializer before registry mutations. Both maps contain precisely Store and Deflate. All 65,536 lookup keys matched Lean. Native checks cover wrapper identity, exact registered decompressor functions, level-5 compression and returned bytes. Six independent literal control rows rejected six altered bindings. Public ZIP round trips verify the built-in codecs on binary payloads and exact unsupported-method error identity for other keys.

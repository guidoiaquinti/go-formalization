# Independent review of `time.loadTzinfoFromZip`

**Verdict: FAITHFUL**

Evidence SHA-256: `1185532da86b00fa1af3e8e50dc8be0f14f52a1bd3c3240c3305f415e42d3bc7`

The pinned loader reads the end record from the exact final 22 bytes, uses its central-directory offset and scans the specified entry count. It matches names byte for byte and selects the first match. Stored entries validate the local header and skip its name and extra fields before reading the declared payload. An unsupported central method returns its compression error before attempting local header validation.

The pinned Go 1.27.0 darwin/arm64 and Lean comparison passed 60,410 rows, including 410 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Eight independent fixtures constructed with archive/zip rejected eight wrong outcomes. They distinguish the first of two different duplicate payloads, stored empty data, case-sensitive lookup, exact missing-path behavior, corrupt local and directory offsets, unsupported-method precedence and a trailing archive comment. The model covers regular files with structurally bounded central records.

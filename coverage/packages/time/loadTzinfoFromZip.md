# Independent review of `time.loadTzinfoFromZip`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneZip.lean) · [Comparison](../../../difftest/time/zone-zip/check.go)

Evidence SHA-256: `68642b6156315029837b6b426f7461346eb32b20f2f0f205652843e7f9474fe2`

The pinned loader reads the end record from the exact final 22 bytes, uses its central-directory offset and scans the specified entry count. It matches names byte for byte and selects the first match. Stored entries validate the local header and skip its name and extra fields before reading the declared payload. An unsupported central method returns its compression error before attempting local header validation.

The pinned Go 1.27.0 darwin/arm64 and Lean comparison passed 60,410 rows, including 410 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Eight independent fixtures constructed with archive/zip rejected eight wrong outcomes. They distinguish the first of two different duplicate payloads, stored empty data, case-sensitive lookup, exact missing-path behavior, corrupt local and directory offsets, unsupported-method precedence and a trailing archive comment. The model covers regular files with structurally bounded central records.

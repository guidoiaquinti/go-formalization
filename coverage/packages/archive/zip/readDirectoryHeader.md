# Independent review of `archive/zip.readDirectoryHeader`

**Verdict: FAITHFUL**

Evidence SHA-256: `fe631e8ced04e9cb8e4633c2fc39adc87fbd5f7f87b7596c11be80627fb3f2a8`

Reviewed pinned Go 1.27.0 `src/archive/zip/reader.go:356`. Checks fixed signature before touching the receiver and then parses variable fields. Empty and short fixed reads, and an empty variable read after a complete fixed header, have distinct error and state observations. UTF-8 is inferred from raw name and comment bytes and the flag. Independent exact cases distinguish partial ZIP64 replacement and repeated offset fields, raw invalid UTF-8, timestamp overwrite and truncated extra data, 100 ns NTFS resolution, and non-UTC zero-offset identity when the DOS timestamp exists.

On darwin/arm64, the targeted Lean executable built successfully. `go run ./difftest/archive/zip/directory-header` matched 1,920 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/directory-header/review` passed ten independent literal headers and rejected ten alternatives. Scope covers a fresh File and a byte-slice reader with bounded extra fields. [Independent control](../../../../difftest/archive/zip/directory-header/review/main.go)

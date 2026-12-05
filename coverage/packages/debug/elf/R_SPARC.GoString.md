# Independent review of `debug/elf.R_SPARC.GoString`

**Verdict: FAITHFUL**

The pinned method narrows its signed receiver to uint32 and enables Go-syntax qualification on the shared enum formatter. Every narrowed input has a matching or preceding assigned name. The theorem fixes `elf.` qualification, all 56 exact names, and the decimal offset from the last name for every higher input. The existing independent suffix list and pinned table match on all 56 entries. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/debug/elf/elf.go#L3363-L3423) · [Lean model](../../../../lean/GoLean/Debug/ELF/SPARCRelocations.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the paired replay passed 116,545 cases per method. It exhausts uint16, adds nine native and narrowing boundaries, and uses 17,000 inputs each from PCG seeds (17,0), (103,0), and (2027,0). Ten independent controls check literal labels, the final-name transition, offsets above uint16, and signed wraparound. Mutations passing false to the qualifier or narrowing to 16 bits failed the all-input theorem. Local 32-bit Go execution remains unverified. [Comparison](../../../../difftest/debug/elf/sparc-relocations/check.go) · [Reviewer control](../../../../difftest/debug/elf/sparc-relocations/review-go-string/main.go)

```sh
make diff TARGET=debug/elf PACKAGE=debug/elf SYMBOL=R_SPARC.GoString
```

Evidence SHA-256: `ed6d09a8a85e8f8ac8d4008f82e8c7170b24934881ace09fc34ecce74b223a37`

# Independent review of `debug/elf.R_ARM.GoString`

**Verdict: FAITHFUL**

The pinned method converts the relocation to `uint32` and requests Go-syntax formatting. The Lean theorem checks the literal `elf.` prefix and the exact names or predecessor offsets after narrowing. It reuses the independent suffix and range specification for `R_ARM.String`.

The exact Go 1.27.0 darwin/arm64 comparison passed 116,545 profiles per method, including all 65,536 uint16 values, nine boundary and wrapping cases, and 17,000 inputs each from PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The independent control checks both public methods on 15 hardcoded names and offsets, including holes, negative inputs and native-width wrapping. Removing the prefix fails the qualified theorem and gives `R_ARM_CALL` instead of `elf.R_ARM_CALL` at 28.

```sh
make diff TARGET=debug/elf PACKAGE=debug/elf SYMBOL=R_ARM.GoString
```

[Model](../../../lean/GoLean/Debug/ELF/ARMRelocations.lean) · [Comparison](../../../difftest/debug/elf/arm-relocations/check.go) · [Independent control](../../../difftest/debug/elf/arm-relocations/review/main.go)

Evidence SHA-256: `ece7832be9cac73bc462d3f8bfff2299f8cfd3498d145097905118c192469e5d`

# Independent review of `debug/elf.R_ALPHA.String`

**Verdict: FAITHFUL**

The pinned method narrows its input to `uint32` and looks up the Alpha relocation name. The proof compares all 28 exact names to an independent suffix table and proves the predecessor-offset rule for every larger narrowed value.

The exact Go 1.27.0 darwin/arm64 comparison passed 116,545 profiles, including all 65,536 uint16 values, nine boundary and wrapping cases, and 17,000 inputs each from PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. Nine independent controls use fixed labels and offsets around the largest assigned value, negative indexes, and wrapping at 2³². Changing index 23 to `R_ALPHA_IMMED_BR_HI32` fails the finite proof and the native/Lean expected result for that index.

```sh
make diff TARGET=debug/elf PACKAGE=debug/elf SYMBOL=R_ALPHA.String
```

[Model](../../../lean/GoLean/Debug/ELF/AlphaRelocations.lean) · [Comparison](../../../difftest/debug/elf/alpha-relocations/check.go) · [Independent control](../../../difftest/debug/elf/alpha-relocations/review/main.go)

Evidence SHA-256: `60dd65fb25ce70813386c770d82c9772d0dd3e3d89d4e5c2373f3744f945ab84`

# Independent review of `hash/fnv.sum128a.UnmarshalBinary`

**Verdict: FAITHFUL**

The pinned method checks the marker before the total length, preserves state on either error, and decodes the big-endian payload on success. The Lean specification proves all three outcomes for every input byte list in the non-nil receiver projection. The 128-bit proof relates the separate limbs to a single positional fold.

The pinned comparison and control passed on Go 1.27.0, Darwin arm64. The driver matched 300,172 profiles across the six variants, including 50,001 seeded cases per variant with PCG pairs (17,18), (103,104), and (2027,2028), plus fixed cases. The native control matched an asymmetric payload and checked both error messages and preserved state. It rejected the length-first mutant for all six variants. Nil receivers and error identity are outside the claim.

[Lean model](../../../../lean/GoLean/Hash/Fnv/Unmarshal.lean) · [Comparison](../../../../difftest/hash/fnv/unmarshal/check.go) · [Reviewer control](controls/Unmarshal/main.go)

```sh
make diff TARGET=hash/fnv PACKAGE=hash/fnv SYMBOL=sum128a.UnmarshalBinary
```

Evidence SHA-256: `a37ae56a3368ac8c854717bb15296336da6e879f9bd6a3a62efe31c12a941a54`

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.

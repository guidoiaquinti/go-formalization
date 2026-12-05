# Independent review of `path.IsAbs`

**Verdict: FAITHFUL**

## Current revalidation

Checked the pinned empty guard and leading-byte comparison against the Lean theorem for arbitrary byte lists. The exact differential replay passed 116,793 profiles on Go 1.27.0 darwin/arm64. All nine control cases passed, and the any-slash mutant failed on three inputs.

Evidence SHA-256: `a53fe267cbf35bbd563e73069b21823de012c67f5c9e3c3e2a10d044a97f70ad`

The pinned source first checks for a nonempty string and then compares byte zero with slash. The model mirrors the guard and byte comparison, and the theorem characterizes success as a slash cons with an arbitrary tail. The native oracle compares the actual public declaration with an independent prefix predicate, including malformed UTF-8 bytes.

The exact differential covers 116,793 Go and Lean profiles on darwin/arm64. It enumerates strings of length zero through two and samples longer strings using PCG seeds (17,0), (103,0), and (2027,0). The independent control checks nine explicit cases. Internal slash, leading space, and drive-like syntax reject an any-slash mutant, while a leading slash still succeeds with NUL or malformed UTF-8 following it. This claim concerns byte syntax and excludes filesystem interpretation.

Run `make diff TARGET=path PACKAGE=path SYMBOL=IsAbs` or run the standalone control with `go run ./coverage/packages/path/controls/IsAbs/main.go`.

The pinned comparison and its reviewer control passed on Go 1.27.0, darwin/arm64. The theorem proves equivalence to having slash as the first byte for every input, including empty input.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `dfbc63152e6bec6f2c3ecfe5c85bd28470b3efa57a723932fd01beb9a6e28c9f`.

## Earlier revalidation

Reviewed the empty guard and slash-prefix theorem for arbitrary byte strings. All nine controls passed and rejected the any-slash alternative on three inputs. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 116,793 raw-byte profiles using PCG seeds (17,0), (103,0), and (2027,0).

Previous fingerprint `b25f46c24d9a16afad311d6c913827c1fb0119fce30b564a98bab9cd7c802ea4`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

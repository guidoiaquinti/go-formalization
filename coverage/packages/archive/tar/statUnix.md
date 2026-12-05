# Independent review of `archive/tar.statUnix`

**Verdict: FAITHFUL**

The pinned helper returns without changes for a non-`*Stat_t` Sys value. For a valid Unix stat record with name lookups disabled, the model copies UID, GID, access time, and change time. The ordinary-header theorem preserves prior signed device values and opaque fields. For both character and block headers, the device theorems characterize Linux and Darwin separately by explicit bit extraction. Other Unix device layouts, name lookups and caching, and malformed or typed nil stat records are outside this review. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/archive/tar/stat_unix.go#L26) · [Lean model](../../../lean/GoLean/Archive/Tar/StatUnix.lean)

On Darwin/arm64, the exact Go 1.27.0 and Lean 4.35.0 replay passed 50,432 profiles. The corpus uses three native filesystem results, 29 fixed synthetic cases and 16,800 each from PCG seeds (17,512), (103,512), and (2027,512). The reviewer control passed for regular, character, and block header flags. It uses distinct access, change and modification timestamps, high UID/GID values, a signed Darwin device encoding with its high major bit set, and signed or wide prior device fields that must survive the ordinary case. A nonpointer Sys value preserves the entire header. The Linux proof is compiled, while Linux native runtime execution remains unverified here. [Comparison](../../../difftest/archive/tar/stat-unix/check.go) · [Reviewer control](../../../difftest/archive/tar/stat-unix/review/main.go)

Restricting device decoding to block headers failed the branch proofs. Masking the Darwin major number to seven bits instead of eight failed the independent extraction proof. [Lean model](../../../lean/GoLean/Archive/Tar/StatUnix.lean)

The replacement device proofs compare symbolic bit indices and use kernel-checked finite mask decisions. Lean reported only `propext` and `Quot.sound` for both registered device theorems. Dropping the highest bit of either major-number mask failed the corresponding proof. The exact 50,432-profile comparison and the independent reviewer control passed again with the replacement proofs.

Evidence SHA-256: `cf4d2db77a03a9ffc7f01765d874ef23b074e1f48b6029f39265c3c913e48caf`

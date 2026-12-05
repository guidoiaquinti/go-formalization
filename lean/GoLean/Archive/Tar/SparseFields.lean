import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:306. A sparse entry exposes the suffix. -/
def sparseArrayEntry (length index : Nat) : BlockView :=
  ⟨index * 24, length - index * 24⟩

/-- Go 1.27.0 archive/tar/format.go:308. Counts complete sparse entries. -/
def sparseArrayMaxEntries (length : Nat) : Nat := length / 24

/-- Go 1.27.0 archive/tar/format.go:307. The extension flag follows complete entries.
The comparison supplies a storage byte at this position. -/
def sparseArrayIsExtended (length : Nat) : BlockView :=
  ⟨24 * sparseArrayMaxEntries length, 1⟩

/-- Go 1.27.0 archive/tar/format.go:312–313. -/
def sparseElemOffset : BlockView := ⟨0, 12⟩
def sparseElemLength : BlockView := ⟨12, 12⟩

private def signedByte (b : Nat) : Int := if b < 128 then b else (b : Int) - 256

/-- Go 1.27.0 archive/tar/format.go:237–247. Treats the checksum field as spaces
and sums the remaining bytes as unsigned and signed bytes. -/
def blockComputeChecksum (bytes : List Nat) : Nat × Int :=
  let normalized := bytes.take 148 ++ List.replicate 8 32 ++ bytes.drop 156
  normalized.foldl (fun (u, s) b => (u + b, s + signedByte b)) (0, 0)

theorem sparseArrayEntry_suffix (length index : Nat) :
    sparseArrayEntry length index = ⟨index * 24, length - index * 24⟩ := rfl
theorem sparseArrayMaxEntries_complete (length : Nat) :
    sparseArrayMaxEntries length = length / 24 := rfl
theorem sparseArrayIsExtended_position (length : Nat) :
    sparseArrayIsExtended length = ⟨24 * sparseArrayMaxEntries length, 1⟩ := rfl
theorem sparseElemOffset_span : sparseElemOffset = ⟨0, 12⟩ := rfl
theorem sparseElemLength_span : sparseElemLength = ⟨12, 12⟩ := rfl

theorem blockComputeChecksum_ignores_field (before fieldA fieldB after : List Nat)
    (prefixLength : before.length = 148) (lenA : fieldA.length = 8) (lenB : fieldB.length = 8) :
    blockComputeChecksum (before ++ fieldA ++ after) =
      blockComputeChecksum (before ++ fieldB ++ after) := by
  simp [blockComputeChecksum, List.drop_append, prefixLength, lenA, lenB]

end GoLean.Archive.Tar

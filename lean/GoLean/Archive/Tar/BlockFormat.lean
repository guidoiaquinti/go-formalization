import GoLean.Archive.Tar.NumericFields
import GoLean.Archive.Tar.SparseFields

namespace GoLean.Archive.Tar

private def magicUSTAR : List Nat := [117, 115, 116, 97, 114, 0]
private def versionUSTAR : List Nat := [48, 48]
private def magicGNU : List Nat := [117, 115, 116, 97, 114, 32]
private def versionGNU : List Nat := [32, 0]
private def trailerSTAR : List Nat := [116, 97, 114, 0]

private def field (bytes : List Nat) (offset length : Nat) : List Nat :=
  (bytes.drop offset).take length

private def stamp (bytes : List Nat) (offset : Nat) (contents : List Nat) : List Nat :=
  bytes.take offset ++ contents ++ bytes.drop (offset + contents.length)

/-- Go 1.27.0 archive/tar/format.go:178–201. Accepts either checksum convention
and recognizes STAR ahead of the generic USTAR/PAX magic. -/
def blockGetFormat (bytes : List Nat) : Nat :=
  let (u, s) := blockComputeChecksum bytes
  match parseOctal (field bytes 148 8) with
  | none => 0
  | some value =>
    if value != (u : Int) && value != s then 0 else
      let magic := field bytes 257 6
      if magic == magicUSTAR && field bytes 508 4 == trailerSTAR then 16
      else if magic == magicUSTAR then 6
      else if magic == magicGNU && field bytes 263 2 == versionGNU then 8
      else 1

/-- Go 1.27.0 archive/tar/format.go:205–232. Missing output denotes invalid flags. -/
def blockSetFormat (width : Nat) (bytes : List Nat) (flags : BitVec width) :
    Option (List Nat) := do
  let marked ←
    if formatHas flags (BitVec.ofNat width 1) then some bytes
    else if formatHas flags (BitVec.ofNat width 8) then
      some (stamp (stamp bytes 257 magicGNU) 263 versionGNU)
    else if formatHas flags (BitVec.ofNat width 16) then
      some (stamp (stamp (stamp bytes 257 magicUSTAR) 263 versionUSTAR) 508 trailerSTAR)
    else if formatHas flags (BitVec.ofNat width 6) then
      some (stamp (stamp bytes 257 magicUSTAR) 263 versionUSTAR)
    else none
  let updated := formatOctal width 7 (blockComputeChecksum marked).1
  return stamp marked 148 (updated.bytes ++ [32])

theorem blockGetFormat_bad_checksum (bytes : List Nat) (value : Int)
    (parsed : parseOctal (field bytes 148 8) = some value)
    (differentU : value ≠ (blockComputeChecksum bytes).1)
    (differentS : value ≠ (blockComputeChecksum bytes).2) :
    blockGetFormat bytes = 0 := by
  simp [blockGetFormat, parsed, differentU, differentS]

theorem blockSetFormat_v7 (width : Nat) (bytes : List Nat) (flags : BitVec width)
    (v7 : formatHas flags (BitVec.ofNat width 1) = true) :
    blockSetFormat width bytes flags =
      some (stamp bytes 148 ((formatOctal width 7 (blockComputeChecksum bytes).1).bytes ++ [32])) := by
  simp [blockSetFormat, v7]

end GoLean.Archive.Tar

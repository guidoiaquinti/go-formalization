import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseFields

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [length, capacity, selected, offset, base, step, stored] := row
    | throw (IO.userError "expected sparse field and checksum profile")
  let length := length.toNat
  let capacity := capacity.toNat
  let sparse := sparseArrayEntry length selected.toNat
  let extended := sparseArrayIsExtended length
  let entryFields := [sparse, extended,
    ⟨sparse.start + sparseElemOffset.start, sparseElemOffset.length⟩,
    ⟨sparse.start + sparseElemLength.start, sparseElemLength.length⟩]
  let text := entryFields.map fun f =>
    let i := f.start + offset.toNat % f.length
    let before := (base.toNat + i * step.toNat) % 256
    s!"{f.start} {f.length} {capacity - f.start} {before} {255 - before}"
  let header := (List.range 512).map fun i =>
    if 148 ≤ i ∧ i < 156 then stored.toNat else (base.toNat + i * step.toNat) % 256
  let (u, s) := blockComputeChecksum header
  return s!"{sparseArrayMaxEntries length} | {String.intercalate " | " text} | {u} {s}"

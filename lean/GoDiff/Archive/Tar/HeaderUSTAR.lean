import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.HeaderUSTAR

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [offset, seed, step] := row | throw (IO.userError "expected header profile")
  let header := (List.range 512).map fun i => (seed.toNat + i * step.toNat) % 256
  let fields := [headerUSTARV7 header, headerUSTARMagic header, headerUSTARVersion header, headerUSTARUserName header, headerUSTARGroupName header, headerUSTARDevMajor header, headerUSTARDevMinor header, headerUSTARPrefix header]
  let text := fields.map fun view =>
    let i := view.start + offset.toNat % view.length
    let before := header[i]!
    let after := (header.set i (255 - before))[i]!
    s!"{view.start} {view.length} {header.length - view.start} {before} {after}"
  return String.intercalate " | " text

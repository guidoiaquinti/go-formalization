import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.HeaderSTAR

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [offset, seed, step] := row | throw (IO.userError "expected header profile")
  let header := (List.range 512).map fun i => (seed.toNat + i * step.toNat) % 256
  let fields := [headerSTARV7 header, headerSTARMagic header, headerSTARVersion header, headerSTARUserName header, headerSTARGroupName header, headerSTARDevMajor header, headerSTARDevMinor header, headerSTARPrefix header, headerSTARAccessTime header, headerSTARChangeTime header, headerSTARTrailer header]
  let text := fields.map fun view =>
    let i := view.start + offset.toNat % view.length
    let before := header[i]!
    s!"{view.start} {view.length} {header.length - view.start} {before} {255 - before}"
  return String.intercalate " | " text

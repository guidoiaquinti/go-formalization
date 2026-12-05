import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.HeaderGNU

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [offset, seed, step] := row | throw (IO.userError "expected header profile")
  let fields := [headerGNUV7, headerGNUMagic, headerGNUVersion, headerGNUUserName, headerGNUGroupName, headerGNUDevMajor, headerGNUDevMinor, headerGNUAccessTime, headerGNUChangeTime, headerGNUSparse, headerGNURealSize]
  let text := fields.map fun view =>
    let i := view.start + offset.toNat % view.length
    let before := (seed.toNat + i * step.toNat) % 256
    s!"{view.start} {view.length} {512 - view.start} {before} {255 - before}"
  return String.intercalate " | " text

import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.FlatePoolConstructors

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [mode, matching, failed] := row |
    throw (IO.userError "expected kind, matching pool entry and reader reset result")
  if mode == 0 then
    let (reused, reset) := newFlateReader (matching != 0) (failed != 0)
    return s!"{reused}:{if reset then 1 else 0}"
  else
    let (reused, level) := newFlateWriter (matching != 0)
    return s!"{reused}:{level.getD 0}"

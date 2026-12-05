import GoDiff.Math.Bits.Tuple
import GoLean.IO.Copy

open GoLean.IO

private def steps : List Int → List CopyStep
  | n :: readError :: written :: writeError :: rest =>
    ⟨n.toNat, readError.toNat, written, writeError.toNat⟩ :: steps rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let _ :: script := row | throw (IO.userError "expected case marker")
  let (n, err) := copyBufferCore (steps script)
  return s!"{n} {err}"

import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.ReaderConstructors

open GoLean.Archive.Zip

private def receipt : Int → InitReceipt
  | 0 => .ok
  | 1 => .insecure
  | 2 => .format
  | _ => .readFailure

def main : IO Unit := runTuple fun row => do
  let [mode, size, opened, stated, status] := row |
    throw (IO.userError "expected reader mode, size, file access and initialization result")
  if mode == 2 then return toString (readCloserClose status.toNat)
  let (retained, err) := if mode == 0 then newReader size (receipt status)
    else openReader (opened != 0) (stated != 0) (receipt status)
  return s!"{retained}:{err}"

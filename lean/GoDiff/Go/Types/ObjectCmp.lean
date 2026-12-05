import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ObjectCmp

open GoLean.Go.Types.ObjectCmp

private def decode : List Int → IO (Option Object × List Int)
  | -1 :: rest => pure (none, rest)
  | id :: exported :: size :: packageSize :: raw => do
    let name := (raw.take size.toNat).map (fun n => UInt8.ofNat n.toNat)
    let remainder := raw.drop size.toNat
    let package := if packageSize < 0 then none else
      some ((remainder.take packageSize.toNat).map fun n => UInt8.ofNat n.toNat)
    return (some ⟨id.toNat, exported == 1, name, package⟩, remainder.drop packageSize.toNat)
  | _ => throw (IO.userError "incomplete object descriptor")

def main : IO Unit := runTuple fun row => do
  let (left, raw) ← decode row
  let (right, tail) ← decode raw
  if !tail.isEmpty then throw (IO.userError "extra object metadata")
  return match cmp left right with
  | .error () => "panic"
  | .ok .lt => "-1"
  | .ok .eq => "0"
  | .ok .gt => "1"

import GoLean.Runtime.SliceAllocation
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.SliceAllocation

private def failure : Failure → String
  | .length => "len"
  | .capacity => "cap"

private def bytes (xs : List Nat) : String := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, width, length, capacity] =>
    let describe : Except Failure Nat → String
      | .ok n => s!"ok:{n}"
      | .error e => failure e
    return s!"{describe (makeslice width.toNat length capacity)}|{describe (makeslice64 width.toNat length capacity)}"
  | [1, width, length, sourceLength] =>
    let source := (List.range sourceLength.toNat).map (·+1)
    match makeslicecopy width.toNat length source with
    | .ok values => return bytes values
    | .error e => return failure e
  | [2, width, dst, src, fromOffset, toOffset] =>
    let storage := List.range 32
    let (n, after) := slicecopy width.toNat dst.toNat src.toNat fromOffset.toNat toOffset.toNat storage
    return s!"{n}:{bytes after}"
  | [3] => return failure panicmakeslicelen
  | [4] => return failure panicmakeslicecap
  | _ => throw (IO.userError "invalid runtime slice allocation row")

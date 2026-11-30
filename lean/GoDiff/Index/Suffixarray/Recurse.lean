import GoLean.Index.Suffixarray.Recurse
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def wire (r : RecurseView width) : String :=
  let render (xs : List (BitVec width)) := String.intercalate "," (xs.map (toString ∘ BitVec.toInt))
  let head (x : Option (BitVec width)) := x.map (toString ∘ BitVec.toInt) |>.getD "-"
  let storage := match r.storage with
    | .old => "old"
    | .middle => "middle"
    | .fresh => "fresh"
  s!"{storage}/{head r.oldHead}/{head r.middleHead}/{render r.sorted}/{render r.packed}"

private def fixture (middle old : Nat) (ids : List Int) : List (BitVec width) × List (BitVec width) :=
  (List.replicate ids.length 79 ++ List.replicate middle 73 ++ ids.map (BitVec.ofInt width),
    List.replicate old 71)

def main : IO Unit := runTuple fun row => do
  let middle :: old :: ids := row | throw (IO.userError "expected recursive SA-IS fixture")
  let (a,b) := fixture middle.toNat old.toNat ids
  let x := recurse32 a b ids.length
  let (c,d) := fixture middle.toNat old.toNat ids
  let y := recurse64 c d ids.length
  return s!"{wire x}|{wire y}"

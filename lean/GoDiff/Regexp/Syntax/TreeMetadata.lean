import GoLean.Regexp.Syntax.TreeMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.TreeMetadata

private def blocks : Nat → List Int → List (List Nat) → Option (List (List Nat) × List Int)
  | 0, tail, result => some (result.reverse, tail)
  | fuel + 1, size :: tail, result =>
    if size < 0 || tail.length < size.toNat then none
    else blocks fuel (tail.drop size.toNat) ((tail.take size.toNat).map Int.toNat :: result)
  | _ + 1, [], _ => none

private def nodes : Nat → List Int → Array Node → Option (Array Node)
  | 0, [], result => some result
  | fuel + 1, op :: flags :: minimum :: maximum :: cap :: runes :: kids :: rest, result => do
    if runes < 0 || kids < 0 || rest.length < runes.toNat + kids.toNat then none else
    let childTail := rest.drop runes.toNat
    let tail := childTail.drop kids.toNat
    let ([name], next) ← blocks 1 tail [] | none
    nodes fuel next (result.push ⟨op.toNat, flags.toNat, rest.take runes.toNat,
      childTail.take kids.toNat, minimum, maximum, cap, name⟩)
  | _, _, _ => none

private def namesWire (array : Array (List Nat)) : String :=
  s!"{array.size}:" ++ String.intercalate ";" (array.toList.map fun s =>
    String.intercalate "," (s.map toString))

private def checked (format : α → String) : Except String α → String
  | .ok value => format value
  | .error message => "panic:" ++ message

def main : IO Unit := runTuple fun row => do
  let x :: y :: count :: slots :: rest := row | throw (IO.userError "expected tree fixture")
  let some (initial, tail) := blocks slots.toNat rest [] | throw (IO.userError "invalid initial names")
  let some graph := nodes count.toNat tail #[] | throw (IO.userError "invalid node vector")
  let fill := fillCapNames graph x initial.toArray
  return String.intercalate "|" [
    checked toString (regexpEqual graph x y), checked toString (maxCap graph x),
    checked namesWire (capNames graph x), fill.error ++ ":" ++ namesWire fill.names]

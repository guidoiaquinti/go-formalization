import GoDiff.Math.Bits.Tuple
import GoLean.Errors.As

open GoLean.Errors

private def parseTrees : Nat → Nat → List Nat → Option (List AsTree × List Nat)
  | _, 0, row => some ([], row)
  | fuel + 1, count + 1, token :: present :: assignable :: custom :: kind :: size :: tail => do
    let (children, tail) ← parseTrees fuel size tail
    let (rest, tail) ← parseTrees fuel count tail
    return (.node token (present != 0) assignable custom kind children :: rest, tail)
  | _, _, _ => none

def main : IO Unit := runTuple fun row => do
  let mode :: shape :: slot :: input := row.map Int.toNat
    | throw (IO.userError "expected errors.As mode, target, slot and tree")
  let some ([root], []) := parseTrees input.length 1 input
    | throw (IO.userError "invalid errors.As tree")
  let result := match mode with
    | 0 => errorAs shape input.length slot root
    | 1 => errorAsSearch input.length slot root
    | 2 => errorAsType input.length root
    | _ => errorAsTypeSearch input.length slot root
  return String.intercalate " " (([result.code, result.value, result.slot] ++ result.calls).map toString)

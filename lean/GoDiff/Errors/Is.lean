import GoDiff.Math.Bits.Tuple
import GoLean.Errors.Is

open GoLean.Errors

private def decodeResult : Nat → IsResult
  | 1 => .yes
  | 2 => .panic
  | _ => .no

private def parseTrees : Nat → Nat → List Nat → Option (List IsTree × List Nat)
  | _, 0, row => some ([], row)
  | fuel + 1, count + 1, token :: missing :: equality :: custom :: kind :: size :: tail => do
    let (children, tail) ← parseTrees fuel size tail
    let (rest, tail) ← parseTrees fuel count tail
    let method := if custom == 0 then none else some (decodeResult (custom - 1))
    return (.node token (missing != 0) (decodeResult equality) method kind children :: rest, tail)
  | _, _, _ => none

def main : IO Unit := runTuple fun row => do
  let publicRun :: targetNil :: comparable :: input := row
    | throw (IO.userError "expected errors.Is flags and tree")
  let some ([root], []) := parseTrees input.length 1 (input.map Int.toNat)
    | throw (IO.userError "invalid errors.Is tree")
  let (result, calls) := if publicRun != 0 then errorIs (targetNil != 0) (comparable != 0) input.length root
    else errorIsSearch (comparable != 0) input.length [root]
  let code := match result with
    | .no => "0"
    | .yes => "1"
    | .panic => "2"
  return String.intercalate " " (code :: calls.map toString)

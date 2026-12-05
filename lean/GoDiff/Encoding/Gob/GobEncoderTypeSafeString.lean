import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.GobEncoderTypeSafeString

open GoLean.Encoding.Gob

private def decodeState (state : Int) : Option Bool :=
  if state = 1 then some false else if state = 2 then some true else none

private def renderState (state : Option Bool) : String :=
  match state with
  | none => "0"
  | some false => "1"
  | some true => "2"

def main : IO Unit := runTuple fun row => do
  let id :: root :: other :: input := row
    | throw (IO.userError "expected descriptor ID, seen map and name")
  let descriptor : GobEncoderDisplayDescriptor := ⟨input.map (fun b => b.toNat.toUInt8), id⟩
  let seen : Option GobEncoderSeen :=
    if root = -1 then none
    else some fun key => if key = id then decodeState root
      else if key = -1 then decodeState other else none
  let (result, after) := gobEncoderTypeSafeString descriptor seen
  let state := match after with
    | none => "nil"
    | some entries => renderState (entries id) ++ renderState (entries (-1))
  return state ++ String.join (result.map fun b => " " ++ toString b.toNat)

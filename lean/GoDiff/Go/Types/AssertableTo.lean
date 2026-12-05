import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AssertableTo

open GoLean.Go.Types.AssertableTo

def main : IO Unit := runTuple fun row => do
  let [reqM, reqHidden, gotM, gotHidden, foreign, mode] := row
    | throw (IO.userError "expected required methods, offered methods and target kind")
  let make (id code : Nat) := if code = 0 then [] else [(id, code)]
  let required := make 0 reqM.toNat ++ make 1 reqHidden.toNat
  let offered (id : Nat) (code : Int) :=
    if code ≥ 3 && mode != 3 then [] else
      make id (if code ≥ 3 then code.toNat - 2 else code.toNat)
  let methods := offered 0 gotM ++ offered (if foreign = 1 then 2 else 1) gotHidden
  let target := if mode = 0 then Target.invalid
    else if mode = 1 || mode = 4 then Target.interfaceType else Target.concrete methods
  return toString (assertableTo required target)

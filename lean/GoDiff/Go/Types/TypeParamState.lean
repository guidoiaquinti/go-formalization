import GoLean.Go.Types.TypeParamState
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TypeParamState

private def bounds : List Bound :=
  [.none, .invalid 1, .interface 2 2, .interface 3 2, .parameter 4, .concrete 5, .concrete 6]

private def optionNumber (n : Option Nat) : String :=
  (n.map toString).getD "panic"

def main : IO Unit := runTuple fun row => do
  let [o, initial, replacement, i, linked] := row | throw (IO.userError "invalid type-parameter fixture")
  let some first := bounds[initial.toNat]? | throw (IO.userError "invalid initial constraint")
  let some next := bounds[replacement.toNat]? | throw (IO.userError "invalid replacement constraint")
  let (created, objectType) := newTypeParam o.toNat first (if linked == 0 then none else some 99)
  let p := {created with index := i}
  let changed := setConstraint p next
  let final := changed.getD p
  let embed := match final.bound with
    | .implicit embedded => embedded
    | _ => 0
  return s!"{obj created}|{index created}|{constraint created}|{objectType}|{index p}|{optionNumber (underlying p)}|{changed.isNone}|{constraint final}|{optionNumber (underlying final)}|{embed}"

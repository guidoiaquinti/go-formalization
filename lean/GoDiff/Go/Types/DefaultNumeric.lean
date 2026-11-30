import GoLean.Go.Types.DefaultNumeric
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.DefaultNumeric

private def typeView (id : Nat) : TypeView :=
  let basic := match id with
    | 0 | 29 | 33 | 34 | 35 | 36 => none
    | 27 => some ⟨8,false⟩
    | 28 => some ⟨5,false⟩
    | 30 => some ⟨20,true⟩
    | 31 => some ⟨21,false⟩
    | 32 => some ⟨-1,true⟩
    | _ =>
      let kind := Int.ofNat (id - 1)
      some ⟨kind, decide (20 ≤ kind ∧ kind ≤ 23)⟩
  ⟨id, basic⟩

def main : IO Unit := runTuple fun row => do
  let [x,y] := row | throw (IO.userError "invalid default-numeric row")
  let defaults : Defaults := ⟨2,3,28,15,17,18⟩
  let left := typeView x.toNat
  let right := typeView y.toNat
  let maximum := (maxType left right).getD 0
  return s!"{defaultType defaults left}:{maximum}"

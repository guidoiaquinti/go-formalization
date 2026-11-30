import GoLean.Go.Types.NewNamed
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.NewNamed

private def showMethods : Option (List Nat) → String
  | none => "nil"
  | some ids => "[" ++ String.intercalate "," (ids.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let [mode, checker, obj, linked, rhs, methods] := row | throw (IO.userError "invalid named constructor fixture")
  let list := if methods == 0 then none else if methods == 1 then some [] else some [1,2,1]
  let request : Request := ⟨if obj == 0 then none else some obj.toNat, if linked == 0 then none else some 9,
    if rhs == 0 then none else some rhs.toNat, rhs == 3 || rhs == 4, list, checker != 0⟩
  let result := if mode == 0 then newNamed request else checkerNewNamed request
  let some r := result | return "panic"
  return s!"{r.object}|{r.link}|{r.rhs.getD 0}|{showMethods r.methods}|{r.cleanupAdded}|{r.allowNilRHS}|{r.underlying.getD 0}|{r.hasUnder}|{r.hasMethods}"

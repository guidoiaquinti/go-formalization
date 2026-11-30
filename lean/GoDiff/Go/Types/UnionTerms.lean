import GoLean.Go.Types.UnionTerms
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.UnionTerms

private def byId (id : Nat) : Term :=
  newTerm (id % 2 != 0) (id / 2 + 1)

def main : IO Unit := runTuple fun row => do
  let tilde :: typeId :: index :: stop :: raw := row | throw (IO.userError "expected term and union fields")
  let t := newTerm (tilde != 0) typeId.toNat
  let termFields := s!"{t.tilde},{t.typeId}|{termTilde t}|{termType t}|{termString (some t)}:{termString none}"
  match newUnion (raw.map Int.toNat) with
  | none => return termFields ++ "|panic"
  | some ids =>
    let indexed := (unionTerm ids index).map toString |>.getD "panic"
    let yielded := String.intercalate "," ((unionTerms ids stop.toNat).map toString)
    return termFields ++ s!"|shared|{unionLen ids}|{indexed}|{yielded}|{unionUnderlying 1}|{unionString (ids.map byId)}"

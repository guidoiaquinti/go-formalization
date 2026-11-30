import GoLean.Go.Types.InfoLookups
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.InfoLookups

private def object : Nat → Option Object
  | 2 => some ⟨2, some 1, none⟩
  | 3 => some ⟨3, some 3, none⟩
  | 4 => some ⟨4, none, none⟩
  | 5 => some ⟨5, some 3, some 5⟩
  | 6 => some ⟨6, some 3, some 6⟩
  | 7 => some ⟨7, none, none⟩
  | 8 => some ⟨8, some 2, none⟩
  | _ => none

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, expression, types, defn, use] =>
    let d := object defn.toNat
    let u := object use.toNat
    let ty := if types == 2 then some 0 else if types == 3 then some 2 else none
    let obj := (objectOf d u).map Object.identity |>.getD 0
    let result := (typeOf ty (expression == 0) d u).map toString |>.getD "panic"
    return s!"{recordTypes (types != 0)}|{obj}|{result}"
  | [1, name, defn, imp] =>
    let result := pkgNameOf (name != 0) (object defn.toNat) (object imp.toNat)
    return toString (result.getD 0)
  | _ => throw (IO.userError "invalid Info lookup receipt")

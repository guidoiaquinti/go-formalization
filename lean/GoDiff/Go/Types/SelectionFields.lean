import GoLean.Go.Types.SelectionFields
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.SelectionFields

private def indexString : Option (List Int) → String
  | none => "nil"
  | some xs => "[" ++ String.intercalate "," (xs.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let s ← match row with
    | [0] => pure none
    | 1 :: k :: r :: o :: ind :: hasIndex :: path =>
      pure (some (⟨k, r.toNat, o.toNat, if hasIndex == 0 then none else some path, ind != 0⟩ : Selection))
    | _ => throw (IO.userError "invalid selection fixture")
  match kind s, recv s, obj s, index s, indirect s with
  | some k, some r, some o, some idx, some ind =>
    return s!"{k}|{r}|{o}|{indexString idx}|{ind}"
  | _, _, _, _, _ => return "panic|panic|panic|panic|panic"

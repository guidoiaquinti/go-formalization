import GoLean.Go.Types.LazyStubs
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.LazyStubs

def main : IO Unit := runTuple fun row => do
  let [op,shape,aux] := row | throw (IO.userError "invalid lazy stub row")
  let r : State := match shape with
    | 0 => none
    | 1 => some ⟨0,0,false⟩
    | 2 => some ⟨1,0,false⟩
    | 3 => some ⟨1,2,false⟩
    | _ => some ⟨1,3,true⟩
  let result ← match op with
    | 0 => pure (parent r)
    | 1 => pure (pos r)
    | 2 => pure (pkg r)
    | 3 => pure (name r)
    | 4 => pure (type r)
    | 5 => pure (exported r)
    | 6 => pure (id r)
    | 7 => pure (string r)
    | 8 => pure (order r)
    | 9 => pure (setType r aux.toNat)
    | 10 => pure (setOrder r aux.toNat)
    | 11 => pure (setParent r aux.toNat)
    | 12 => pure (sameId r aux.toNat (toString aux) (aux != 0))
    | 13 => pure (scopePos r)
    | 14 => pure (setScopePos r aux.toNat)
    | _ => throw (IO.userError "invalid stub")
  let state := (result.after.map fun s => s!"{s.scopeId}:{s.objectId}:{s.resolved}").getD "nil"
  return result.panicMessage ++ "|" ++ state

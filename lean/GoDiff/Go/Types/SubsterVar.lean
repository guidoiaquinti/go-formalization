import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubsterVar

open GoLean.Go.Types.SubsterVar
open GoLean.Go.Types.Clone (PointerView)
open GoLean.Go.Types.CloneVar (VarData)

def main : IO Unit := runTuple fun row => do
  let identity :: source :: origin :: outcome :: metadata := row |
    throw (IO.userError "expected identity, input type, origin and delegated outcome")
  let input : Option (PointerView VarData) := if identity < 0 then none else
    some ⟨some identity.toNat, ⟨metadata, source.toNat,
      if origin == 0 then none else some origin.toNat⟩⟩
  let result := substVar input fun t =>
    if t != source.toNat then .error "wrong delegated input"
    else if outcome < 0 then .error "nil typ"
    else .ok outcome.toNat
  return match result with
  | .error msg => msg
  | .ok none => "nil"
  | .ok (some value) =>
    let storage := if value.identity == some identity.toNat then "kept" else "new"
    let fields := [Int.ofNat value.value.typeIdentity, Int.ofNat (value.value.origin.getD 0)] ++ value.value.metadata
    storage ++ ":" ++ String.intercalate "," (fields.map toString)

import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubsterTuple

open GoLean.Go.Types.SubsterTuple

def main : IO Unit := runTuple fun row => do
  let identity :: length :: rest := row | throw (IO.userError "missing tuple row")
  let vars := (rest.take length.toNat).map Int.toNat
  let script := (rest.drop length.toNat).map fun code =>
    if code < 0 then GoLean.Go.Types.SubstList.Decision.panic
    else if code == 0 then .keep else .replace code.toNat
  let input := if identity < 0 then none else some ⟨identity.toNat, vars⟩
  return match substTuple input script with
  | .error () => "nil typ"
  | .ok none => "nil"
  | .ok (some tuple) =>
    let storage := if tuple.identity == identity.toNat then "kept" else "new"
    storage ++ ":" ++ String.intercalate "," (tuple.vars.map toString)

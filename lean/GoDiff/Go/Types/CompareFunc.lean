import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CompareFunc

open GoLean.Go.Types.CompareFunc

private def decode (row : List Int) : IO (Option FunctionView × List Int) := do
  let id :: exported :: nameLength :: pathLength :: bytes := row
    | throw (IO.userError "incomplete function comparison profile")
  let name := (bytes.take nameLength.toNat).map Int.toNat
  let rest := bytes.drop nameLength.toNat
  let path := (rest.take pathLength.toNat).map Int.toNat
  let view := if id == 0 then none else some ⟨id.toNat, exported == 1, name, path⟩
  return (view, rest.drop pathLength.toNat)

def main : IO Unit := runTuple fun row => do
  let (a, rest) ← decode row
  let (b, _) ← decode rest
  return match compareFunc a b with
  | none => "nil receiver panic"
  | some result => toString result

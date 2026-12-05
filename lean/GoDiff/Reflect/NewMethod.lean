import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.NewMethod

open GoLean.Reflect.NewMethod

private def render : Except Nat PointerShape → String
  | .error code => s!"e{code}"
  | .ok s => s!"{s.elem}:{s.address}:{if s.zeroed then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let typ :: address :: path := row | throw (IO.userError "expected reflect allocation fixture")
  let typ := if typ < 0 then none else some typ.toNat
  return String.intercalate " " [render (newValue typ), render (newAt typ address.toNat),
    toString (if methodIsExported (path.map Int.toNat) then 1 else 0)]

import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueNumeric

open GoLean.Reflect

private def render (r : Except String α) (success : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok value => success value

def main : IO Unit := runTuple fun row => do
  let [kind, width, route, a, b, sa, sb] := row
    | throw (IO.userError "expected numeric Value profile")
  let n := kind.toNat
  let r := route.toNat
  let bad := s!"!kind{n}"
  let overFloat := ((valueOverflowFloat n a.toNat).map toString).getD bad
  let oc := ((valueOverflowComplex n a.toNat b.toNat).map toString).getD bad
  let oi := ((valueOverflowInt n width.toNat a.toNat).map toString).getD bad
  let ou := ((valueOverflowUint n width.toNat a.toNat).map toString).getD bad
  let setBool := render (valueSetBool n r (a % 2 == 1)) toString
  let setInt := render (valueSetInt n r width.toNat a.toNat) toString
  let setUint := render (valueSetUint n r width.toNat a.toNat) toString
  let setFloat := render (valueSetFloat n r sa.toNat) toString
  let setComplex := render (valueSetComplex n r sa.toNat sb.toNat) (fun (x,y) => s!"{x}:{y}")
  return s!"{oc}|{overFloat}|{oi}|{ou}|{setBool}|{setFloat}|{setComplex}|{setInt}|{setUint}"

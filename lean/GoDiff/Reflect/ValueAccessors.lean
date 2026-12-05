import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueAccessors

open GoLean.Reflect

private def wire (data : List Nat) : String := String.intercalate "." (data.map toString)

def main : IO Unit := runTuple fun row => do
  let kind :: width :: a :: b :: nil :: method :: nameLen :: rest := row
    | throw (IO.userError "expected Value accessor profile")
  let n := kind.toNat
  let name := (rest.take nameLen.toNat).map Int.toNat
  let value := (rest.drop nameLen.toNat).map Int.toNat
  let bad := s!"!{n}"
  let x := ((valueInt n width.toNat a.toNat).map toString).getD bad
  let y := ((valueUint n width.toNat a.toNat).map toString).getD bad
  let z := ((valueFloat n a.toNat).map toString).getD bad
  let c := ((valueComplex n a.toNat b.toNat).map (fun (r,i) => s!"{r}:{i}")).getD bad
  let isNil := ((valueIsNil n (nil == 1) (method == 1)).map toString).getD bad
  let typ := ((valueType n name).map wire).getD bad
  return s!"{x}|{y}|{z}|{c}|{wire (valueString n name value)}|{valueIsValid n}|{isNil}|{valueKind n}|{typ}"

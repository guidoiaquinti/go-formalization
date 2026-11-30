import GoLean.Go.Types.BindAndList
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.BindAndList

private def param (id : Int) : ParamName :=
  match id with
  | 0 => .nilPointer
  | 1 => .unnamed
  | 2 | 3 => .named "T" false
  | 4 => .named "É" false
  | 5 => .named "int" true
  | _ => .named "any" true

private def typ (id : Int) : Option String :=
  match id with
  | 0 => some "<nil>"
  | 1 => some "int"
  | 2 => some "[]bool"
  | 3 => some "named.X"
  | 4 => some "*string"
  | 5 => typeParamString (param 5)
  | 6 => none
  | _ => some "struct{}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: a :: b :: ids =>
    let r := bindTParams (ids.map Int.toNat) [a, b]
    return r.outcome ++ ":" ++ String.intercalate "," (r.indices.map toString)
  | 1 :: present :: ids =>
    return (typeParamListString (if present == 0 then none else some (ids.map param))).getD "panic"
  | 2 :: present :: ids =>
    return (typeListString (if present == 0 then none else some (ids.map typ))).getD "panic"
  | [3, key] => return (typeParamString (param key)).getD "panic"
  | _ => throw (IO.userError "invalid go/types bind and list row")

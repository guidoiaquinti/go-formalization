import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.Zero

open GoLean.Reflect.Zero

private def parseShape (fuel : Nat) (items : List Int) : IO (Shape × List Int) := do
  let fuel + 1 := fuel | throw (IO.userError "type shape too deep")
  match items with
  | 1 :: tail => pure (.bool, tail)
  | 2 :: tail => pure (.signed, tail)
  | 3 :: tail => pure (.unsigned, tail)
  | 4 :: tail => pure (.float, tail)
  | 5 :: tail => pure (.complex, tail)
  | 6 :: tail => pure (.string, tail)
  | 7 :: tail => pure (.nilable, tail)
  | 8 :: count :: tail =>
    let (element, rest) ← parseShape fuel tail
    return (.array count.toNat element, rest)
  | 9 :: tail =>
    let (first, rest) ← parseShape fuel tail
    let (second, rest) ← parseShape fuel rest
    return (.pair first second, rest)
  | 10 :: tail => pure (.emptyStruct, tail)
  | _ => throw (IO.userError "invalid type shape")

private partial def render : Payload → String
  | .bool value => s!"b{value}"
  | .signed value => s!"i{value}"
  | .unsigned value => s!"u{value}"
  | .float bits => s!"f{bits}"
  | .complex real imag => s!"c{real}:{imag}"
  | .string value => s!"s{value}"
  | .nilValue => "nil"
  | .array elems => "[" ++ String.intercalate "," (elems.map render) ++ "]"
  | .pair first second => "{" ++ render first ++ "," ++ render second ++ "}"
  | .emptyStruct => "{}"

def main : IO Unit := runTuple fun row => do
  let typ ← match row with
    | [0] => pure none
    | descriptor :: items => do
      let (shape, rest) ← parseShape 16 items
      if !rest.isEmpty then throw (IO.userError "unconsumed shape tokens")
      pure (some (descriptor.toNat, shape))
    | [] => throw (IO.userError "missing descriptor")
  match reflectZero typ with
  | .error msg => return msg
  | .ok result =>
    return s!"{result.descriptor} {result.canAddr} {result.canSet} {render result.payload}"

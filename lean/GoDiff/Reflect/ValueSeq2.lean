import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueSeq2

open GoLean.Reflect.ValueSeq2

private def fixture (shape : Int) (data : List Int) : IO Receiver := do
  if shape == 8 || shape == 9 then
    return .ready (.stringBytes (data.map Int.toNat))
  let [n] := data | throw (IO.userError "expected sample integer")
  let values := [n, n+1, 2*n]
  match shape with
  | 0 => pure (.ready (.indexed values false))
  | 1 | 2 => pure (.ready (.indexed values true))
  | 3 => pure (.ready (.indexed [] true))
  | 4 => pure (.ready (.pointerArray values))
  | 5 => pure (.ready (.pointerArray []))
  | 6 => pure (.unsupported "*[3]main.element")
  | 7 => pure (.unsupported "int")
  | _ => throw (IO.userError "unknown fixture shape")

private def render : Except String (List Entry) → String
  | .error msg => "!" ++ msg
  | .ok entries => String.intercalate "," (entries.map fun e =>
    s!"{e.index}:{e.value}:{e.rune}:{e.addressable}:{(e.alias.map toString).getD "-"}")

def main : IO Unit := runTuple fun row => do
  let shape :: budget :: data := row | throw (IO.userError "expected fixture and callback budget")
  let receiver ← fixture shape data
  match valueSeq2 receiver with
  | .error msg => return "eager!" ++ msg
  | .ok iterator =>
    let (next, first) := traverse iterator budget.toNat
    let (_, second) := traverse next budget.toNat
    return s!"|{render first}|{render second}"

import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.FunctionBuilders

open GoLean.Reflect.FunctionBuilders

def main : IO Unit := runTuple fun row => do
  let [inputs, outputs, variadic, tail, mode, x, y] := row
    | throw (IO.userError "expected function constructor fixture")
  let signature := match funcOf inputs.toNat outputs.toNat (variadic = 1) (tail = 1) with
    | .error e => s!"e{e}"
    | .ok s => s!"{s.inputs}:{s.outputs}:{if s.variadic then 1 else 0}"
  let call := makeFunc (mode != 3) (if mode = 2 then [1, 1] else [1]) [x, y] fun args =>
    let a := args[0]!
    let b := args[1]!
    match mode with
    | 2 => .ok [⟨1, a+b⟩, ⟨1, a-b⟩]
    | 4 => .ok []
    | 5 => .ok [⟨2, a⟩]
    | 6 => .error 6
    | _ => .ok [⟨1, a+b⟩]
  let results := match call with
    | .error e => s!"e{e}"
    | .ok values => String.intercalate "," (values.map toString)
  return signature ++ " " ++ results

import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeMethodByName

open GoLean.Reflect.TypeMethodByName

def main : IO Unit := runTuple fun row => do
  let marker :: raw := row | throw (IO.userError "missing method descriptor kind")
  let (outcome, fields) ← if marker == 1 then
    match raw with
    | result :: rest => pure (result.toNat, rest)
    | [] => throw (IO.userError "missing interface lookup result")
    else pure (0, raw)
  let [] :: chunks := fields.splitOn (-1) |
    throw (IO.userError "expected separated byte strings")
  let name :: exported := chunks.map (fun bytes => bytes.map (·.toNat.toUInt8)) |
    throw (IO.userError "missing queried method name")
  let descriptor := if marker == 1 then
    Descriptor.interface fun actual => if actual == name && outcome != 0 then some outcome else none
    else .concrete (if marker == 0 then none else some exported) (· + 1)
  return (typeMethodByName descriptor name).map toString |>.getD "miss"

import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: input := row
    | throw (IO.userError "expected target, permissions and string bytes")
  let result := makeString (readOnly == 1) (input.map (fun b => b.toNat.toUInt8)) target.toNat
  return s!"{result.target} {result.flags}" ++
    String.join (result.bytes.map (fun byte => " " ++ toString byte.toNat))

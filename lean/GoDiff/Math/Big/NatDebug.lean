import GoLean.Math.Big.NatDebug
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatDebug

def main : IO Unit := runTuple fun row => do
  let width :: value :: rest := row | throw (IO.userError "expected width, integer and name bytes")
  let name := String.ofList (rest.map (fun c => Char.ofNat c.toNat))
  let out := trace width.toNat name value
  return ifmt width.toNat value ++ "|" ++ String.ofList (out.toList.dropLast)

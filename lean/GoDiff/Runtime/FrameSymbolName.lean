import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FrameSymbolName

open GoLean.Runtime.FrameSymbolName

def main : IO Unit := runTuple fun row => do
  let valid :: length :: names := row | throw (IO.userError "incomplete frame symbol profile")
  let display := (names.take length.toNat).map Int.toNat
  let resolved := if valid == 1 then some ((names.drop length.toNat).map Int.toNat) else none
  return "name:" ++ String.intercalate "," ((symbolName display resolved).map toString)

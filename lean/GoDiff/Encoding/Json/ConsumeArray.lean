import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ConsumeArray

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let depth :: bytes := row | throw (IO.userError "expected depth and buffered bytes")
  let (offset, status) := consumeArray ([112, 58] ++ bytes.map Int.toNat) 2 depth.toNat
  return s!"{offset}|{status}"

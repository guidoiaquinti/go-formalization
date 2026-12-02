import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ConsumeObject

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let depth :: allow :: bytes := row | throw (IO.userError "expected depth, duplicate option and bytes")
  let (offset, status, pointer) :=
    consumeObject ([112, 58] ++ bytes.map Int.toNat) 2 depth.toNat (allow == 1)
  return s!"{offset}|{status}|{String.ofList (pointer.map Char.ofNat)}"

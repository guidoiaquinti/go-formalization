import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.Table

open GoLean.Hash.Crc64

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected polynomial")
  let poly ← wordInput 64 word
  let (table, cached) := publicMakeTable poly
  let rows := (List.finRange 256).map fun i =>
    s!"{(makeTable poly i).toNat}:{(table i).toNat}"
  return String.intercalate " " (toString cached :: rows)

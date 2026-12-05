import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.Digest

open GoLean.Hash.Crc64

def main : IO Unit := runTuple fun row => do
  let present :: word :: table :: initial := row
    | throw (IO.userError "expected receiver flag, CRC, table and optional prefix")
  let word ← wordInput 64 word
  let initial ← initial.mapM (wordInput 8)
  let state : Digest Nat := if present == 0 then none else some (word, table.toNat)
  let copied := (clone state).elim "panic" fun ((value, tab), failed) =>
    s!"{value.toNat}:{tab}:{failed}"
  let bytes := (sum state initial).elim "panic" fun data =>
    String.intercalate " " (data.map fun byte => toString byte.toNat)
  return copied ++ " " ++ bytes

import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Crc64.Update

open GoLean.Hash.Crc64

def main : IO Unit := runTuple fun row => do
  let polynomial :: initial :: data := row
    | throw (IO.userError "expected polynomial, initial CRC and bytes")
  let table := makeTable (← wordInput 64 polynomial)
  let initial ← wordInput 64 initial
  let data ← data.mapM (wordInput 8)
  let (state, n, failed) := write initial table data
  return s!"{(update initial table data).toNat} {(publicUpdate initial table data).toNat} {(checksum data table).toNat} {state.toNat} {n} {failed}"

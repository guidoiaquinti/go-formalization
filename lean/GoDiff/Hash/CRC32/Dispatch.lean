import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.Dispatch

open GoLean.Hash.CRC32
open GoLean.Hash.CRC32.Dispatch

private def wordOutput (word : Option UInt32) : String :=
  word.elim "panic" (fun word => toString word.toNat)

def main : IO Unit := runTuple fun row => do
  let mode :: readyIEEE :: readyCastagnoli :: tableID :: poly :: crc :: input := row
    | throw (IO.userError "expected call mode, initialization, table, word, and bytes")
  let table : TableRef ←
    match tableID with
    | 0 => pure .missing
    | 1 => pure .ieee
    | 2 => pure .castagnoli
    | _ => pure (.other (simpleMakeTable (← wordInput 32 poly).toNat.toUInt32))
  let crc := (← wordInput 32 crc).toNat.toUInt32
  let input ← input.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let state : InitState := ⟨readyIEEE != 0, readyCastagnoli != 0⟩
  if mode == 5 || mode == 6 then
    let digest := if mode == 6 then none else some ⟨crc, table⟩
    let (result, count) := write state digest input
    return s!"{wordOutput (result.map DigestState.word)} {count.elim "panic" toString} {state.ieee}"
  let result ← match mode with
    | 0 => pure (update state crc table input false)
    | 1 => pure (update state crc table input true)
    | 2 => pure (publicUpdate state crc table input)
    | 3 => pure (checksum state table input)
    | 4 => pure (checksumIEEE state input)
    | _ => throw (IO.userError "unknown CRC32 dispatch mode")
  return s!"{wordOutput result.word} {result.initialized.ieee}"

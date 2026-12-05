import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.SlicingUpdate

open GoLean.Hash.CRC32

private def distinctRows : SlicingTable :=
  fun row column => (row.val.toUInt32 + 1) * 0x01020304 ^^^ (column.toUInt32 * 0x01010101)

def main : IO Unit := runTuple fun row => do
  let mode :: p :: start :: input := row
    | throw (IO.userError "expected table mode, polynomial, CRC and bytes")
  let crc := (← wordInput 32 start).toNat.toUInt32
  let poly := (← wordInput 32 p).toNat.toUInt32
  let bytes ← input.mapM fun word => do
    return (← wordInput 8 word).toNat.toUInt8
  let table := if mode == 0 then none
    else if mode == 1 then some (slicingMakeTable poly)
    else some distinctRows
  return (slicingUpdate crc table bytes).elim "panic" (fun x => toString x.toNat)

import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.ReadBlock

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let initial :: raw := row | throw (IO.userError "expected initial CRC and block bytes")
  let crc ← wordInput 32 initial
  let result := readBlock crc (newBitReader (raw.map Int.toNat) true)
  return s!"{result.wantCRC}|{result.blockCRC}|{result.fileCRC}|{result.detail}"

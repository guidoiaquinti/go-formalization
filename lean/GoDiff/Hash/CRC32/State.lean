import GoDiff.Math.Bits.Tuple
import GoLean.Hash.CRC32.State

open GoLean.Hash.CRC32

private def renderBytes (bytes : List UInt8) : String :=
  String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let present :: word :: token :: n :: raw := row |
    throw (IO.userError "expected receiver flag, digest word, table flag, prefix length and backing")
  let bits ← wordInput 32 word
  let backing ← raw.mapM fun value => return (← wordInput 8 value).toNat.toUInt8
  let state := if present == 0 then none else some (Digest.mk bits.toNat.toUInt32 (token != 0))
  let resetState := (reset state).elim "panic" (fun d => s!"{d.word.toNat} {if d.table then 1 else 0}")
  let result := sum state n.toNat backing
  let sumResult := result.returned.elim "panic" renderBytes
  let checksum := (sum32 state).elim "panic" (fun w => toString w.toNat)
  return s!"{size state} {blockSize state}|{checksum}|{resetState}|{sumResult}|{renderBytes result.backing}|{result.reuse}"

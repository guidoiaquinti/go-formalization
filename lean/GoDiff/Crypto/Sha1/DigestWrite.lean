import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestWrite

open GoLean.Crypto.Sha1

private def octets (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let buffered :: length :: raw := row | throw (IO.userError "expected digest write fixture")
  let bytes := raw.map (fun v => BitVec.ofNat 8 v.toNat)
  let result := digestWrite ⟨bytes.take 64, buffered.toNat, BitVec.ofNat 64 length.toNat⟩ (bytes.drop 64)
  return s!"{result.count}|{result.buffer.length.toNat}|{result.buffer.buffered}|{octets result.buffer.scratch}|{octets result.compressed}"

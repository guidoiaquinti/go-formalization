import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestCheckSum

open GoLean.Crypto.Sha1

private def octets (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let buffered :: length :: raw := row | throw (IO.userError "expected digest checksum fixture")
  let bytes := raw.map (fun v => BitVec.ofNat 8 v.toNat)
  let result := digestCheckSum ⟨bytes, buffered.toNat, BitVec.ofNat 64 length.toNat⟩
  return s!"{result.count}|{result.buffer.length.toNat}|{result.buffer.buffered}|{octets result.buffer.scratch}|{octets result.compressed}"

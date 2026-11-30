import GoLean.Archive.Zip.ChecksumRead
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def emit (r : ChecksumReceipt) : String :=
  s!"{r.count}:{r.error}:{r.position.toNat}:{r.sticky}:{r.backendCalls}:{r.hashWrites}:{r.hashSums}:{r.descriptorRead}"

def main : IO Unit := runTuple fun row => do
  let pos :: size :: sticky :: count :: err :: crc :: digest :: laterDigest :: desc :: bytes := row |
    throw (IO.userError "expected checksum reader state and inputs")
  let descriptor := if desc == 0 then none else some (bytes.map Int.toNat)
  let width := BitVec.ofInt 64 size
  let first := checksumRead (BitVec.ofInt 64 pos) width sticky.toNat count.toNat err.toNat crc.toNat digest.toNat descriptor
  let second := checksumRead first.position width first.sticky count.toNat err.toNat crc.toNat laterDigest.toNat descriptor
  return s!"{emit first}|{emit second}"

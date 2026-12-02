import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestAppendBinary

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let buffered :: length :: a :: b :: c :: d :: e :: prefixed :: scratch := row |
    throw (IO.userError "expected digest serialization state")
  let state : DigestResetState := {
    words := [a, b, c, d, e].map (fun n => BitVec.ofNat 32 n.toNat)
    scratch := scratch.map (fun n => BitVec.ofNat 8 n.toNat)
    buffered := buffered.toNat
    length := BitVec.ofNat 64 length.toNat
  }
  let prefixBytes := if prefixed == 1 then [0xff, 0x70] else []
  return String.intercalate "," ((digestAppendBinary prefixBytes state).map (fun octet => toString octet.toNat))

import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestMarshalBinary

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let buffered :: length :: a :: b :: c :: d :: e :: scratch := row |
    throw (IO.userError "expected digest serialization state")
  let state : DigestResetState := {
    words := [a, b, c, d, e].map (fun n => BitVec.ofNat 32 n.toNat)
    scratch := scratch.map (fun n => BitVec.ofNat 8 n.toNat)
    buffered := buffered.toNat
    length := BitVec.ofNat 64 length.toNat
  }
  return String.intercalate "," ((digestMarshalBinary state).map (fun octet => toString octet.toNat))

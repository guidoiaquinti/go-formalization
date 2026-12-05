import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.CbcDecryptBlocks

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

def main : IO Unit := runTuple fun row => do
  let [width, iv, srcLen, src, dstLen, overlap, aes] := row |
    throw (IO.userError "expected CBC fixture")
  let encrypt := List.map (fun b : BitVec 8 => b ^^^ 0xff)
  match GoLean.Crypto.Cipher.cbcDecryptBlocks encrypt (unpack width.toNat iv)
      (List.replicate width.toNat 0x5a) (List.replicate dstLen.toNat 0xa5) (unpack srcLen.toNat src)
      (overlap == 1) (aes == 1) with
  | .error message => return message
  | .ok (output, final, scratch) => return s!"{pack output} {pack final} {pack scratch}"

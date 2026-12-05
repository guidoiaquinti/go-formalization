import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.CtrStream

open GoLean.Crypto.Cipher

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

def main : IO Unit := runTuple fun row => do
  let [len, data, dstLen, overlap, aes] := row | throw (IO.userError "expected stream fixture")
  let encrypt : List (BitVec 8) → List (BitVec 8) := id
  let src := unpack len.toNat data
  match ctrXORKeyStream encrypt 512 0 [] (List.replicate 16 0)
      (List.replicate dstLen.toNat 0xa5) src (overlap == 1) (aes == 1) with
  | .error message => return message
  | .ok (output, buffer, feedback, used) =>
    match ctrXORKeyStream encrypt 512 used buffer feedback (List.replicate 17 0)
        (List.replicate 17 0) false false with
    | .error message => return message
    | .ok (next, _, _, _) => return s!"{pack output} {pack next}"

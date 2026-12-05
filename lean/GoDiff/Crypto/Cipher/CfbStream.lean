import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.CfbStream

open GoLean.Crypto.Cipher

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

def main : IO Unit := runTuple fun row => do
  let [len, data, dstLen, overlap, decrypt] := row |
    throw (IO.userError "expected stream fixture")
  let encrypt := List.map (fun b : BitVec 8 => b ^^^ 0xff)
  let src := unpack len.toNat data
  match cfbXORKeyStream encrypt (decrypt == 1) (overlap == 1) 16
      (List.replicate 16 0) (List.replicate 16 0) (List.replicate dstLen.toNat 0xa5) src with
  | .error message => return message
  | .ok (output, buffer, feedback, used) =>
    match cfbXORKeyStream encrypt (decrypt == 1) false used buffer feedback
        (List.replicate 17 0) (List.replicate 17 0) with
    | .error message => return message
    | .ok (next, _, _, _) => return s!"{pack output} {pack next}"

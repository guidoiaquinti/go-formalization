import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.GcmCounterCryptGeneric

open GoLean.Crypto.Cipher

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

def main : IO Unit := runTuple fun row => do
  let [counter, outSize, srcSize, src] := row |
    throw (IO.userError "expected counter, output size and source")
  let result := gcmCounterCryptGeneric id (List.replicate outSize.toNat 0xa5)
    (unpack srcSize.toNat src) (unpack 16 counter)
  return s!"{result.short} {pack result.output} {pack result.counter}"

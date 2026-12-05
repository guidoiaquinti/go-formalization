import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.CounterCryptGeneric

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

private def masks : List Int → List (List (BitVec 8) × List (BitVec 8))
  | ctr :: mask :: rest => (unpack 16 ctr, unpack 16 mask) :: masks rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let counter :: outSize :: srcSize :: src :: blocks := row |
    throw (IO.userError "expected counter, output size, source and AES blocks")
  let table := masks blocks
  let encrypt := fun ctr => ((table.find? fun pair => pair.1 == ctr).map Prod.snd).getD []
  let result := counterCryptGeneric encrypt (List.replicate outSize.toNat 0xa5)
    (unpack srcSize.toNat src) (unpack 16 counter)
  return s!"{result.short} {pack result.output} {pack result.counter}"

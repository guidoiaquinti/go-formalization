import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.OfbRefill

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - i - 1)))

private def pack (bytes : List (BitVec 8)) : Nat :=
  bytes.foldl (fun value b => value * 256 + b.toNat) 0

def main : IO Unit := runTuple fun row => do
  let [capacity, used, size, output, width, ctr] := row |
    throw (IO.userError "expected buffer and counter descriptors")
  let (filled, final, position) := GoLean.Crypto.Cipher.ofbRefill (List.map (· ^^^ 0xff)) capacity.toNat used.toNat
    (unpack size.toNat output) (unpack width.toNat ctr)
  return s!"{filled.length} {pack filled} {pack final} {position}"

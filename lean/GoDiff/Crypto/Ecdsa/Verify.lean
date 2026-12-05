import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.Verify

def main : IO Unit := runTuple fun row => do
  let r :: s :: signal :: wire := row | throw (IO.userError "expected r, s and ASN.1 callback profile")
  let expected := wire.map fun byte => BitVec.ofNat 8 byte.toNat
  return toString (GoLean.Crypto.Ecdsa.verify r s fun encoded =>
    signal == 2 || (signal == 1 && encoded == expected))

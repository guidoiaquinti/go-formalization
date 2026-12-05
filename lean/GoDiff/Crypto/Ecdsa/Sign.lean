import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.ParseSignature

def main : IO Unit := runTuple fun row => do
  let status :: wire := row | throw (IO.userError "expected signer status and signature bytes")
  let signed : Except String (List (BitVec 8)) :=
    match status with
    | 1 => .error "ecdsa: hash cannot be empty"
    | 2 => .error "negative coordinate"
    | 3 => .error "ecdsa: private key scalar is zero or negative"
    | 4 => .error "input overflows the modulus"
    | _ => .ok (wire.map fun byte => BitVec.ofNat 8 byte.toNat)
  return match GoLean.Crypto.Ecdsa.sign signed with
  | .error problem => problem
  | .ok (r, s) => s!"{r} {s}"

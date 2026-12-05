import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PublicKeyBytes

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [bits, x, y] := row | throw (IO.userError "expected curve bit size and coordinates")
  let hexDigit (n : Nat) := Char.ofNat (if n < 10 then 48 + n else 87 + n)
  return match pointFromAffine bits.toNat x y with
  | .error problem => problem
  | .ok bytes => String.ofList (bytes.flatMap fun b => [hexDigit (b / 16), hexDigit (b % 16)])

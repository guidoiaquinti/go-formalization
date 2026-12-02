import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.NewCTR

open GoLean.Crypto.Internal.Fips140.Aes

private def render : Except String (Int × Nat × Nat × Nat) → String
  | .error message => message
  | .ok (snapshot, low, high, offset) => s!"{snapshot} {low} {high} {offset}"

def main : IO Unit := runTuple fun row => do
  match row with
  | keySize :: bytes =>
    let iv ← bytes.mapM (wordInput 8)
    let block := if keySize = 0 then none else some keySize
    let direct := render (newCTR block iv)
    let exported := render ((newCTRRef block iv).map CTRRef.contents)
    return s!"{direct}|{exported}"
  | _ => throw (IO.userError "expected key size followed by IV bytes")

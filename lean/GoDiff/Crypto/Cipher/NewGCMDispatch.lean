import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewGCMDispatch

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [strict, kind, nonce, tag] := row | throw (IO.userError "expected policy, block and sizes")
  let backend (isAES : Bool) (n t : Int) : Except String String :=
    match newGCMFallback n t (!isAES && kind >= 3) (if kind == 2 then 8 else 16) with
    | .invalidTag => .error "cipher: incorrect tag size given to GCM"
    | .invalidNonce => .error "cipher: the nonce can't have zero length"
    | .invalidBlock => .error "cipher: NewGCM requires 128-bit block cipher"
    | .initialized n t => .ok s!"{if isAES then "aes" else "fallback"} {n} {t}"
    | .custom n t => if kind == 4 then .error "custom failure" else .ok s!"custom {n} {t}"
  match newGCMDispatch (strict == 1) (kind == 0) nonce tag (backend true) (backend false) with
  | .error message => return message
  | .ok value => return value

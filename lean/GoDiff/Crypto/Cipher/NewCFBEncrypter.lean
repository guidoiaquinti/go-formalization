import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewCFBEncrypter

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let direction :: fips :: size :: bytes := row | throw (IO.userError "expected CFB fixture")
  let iv ← bytes.mapM (wordInput 8)
  let decrypt := direction % 2 == 1
  let blockSize := if size = -1 then none else some size
  let (result, calls) := if direction ≥ 2 then newCFB decrypt blockSize iv
    else if decrypt then newCFBDecrypter (fips = 1) blockSize iv
    else newCFBEncrypter (fips = 1) blockSize iv
  let status := match result with
    | .error .prohibited => "prohibited"
    | .error .callback => "callback"
    | .error .invalidIV => "invalid"
    | .ok state =>
      if state.decrypt == decrypt && state.outUsed == iv.length &&
        state.out == List.replicate iv.length 0 && state.next == iv then
        if state.decrypt then "decrypt" else "encrypt"
      else "bad-state"
  return s!"{status}|{calls}"

import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PublicKeyEqual

def main : IO Unit := runTuple fun row => do
  let [profile, a, b] := row | throw (IO.userError "expected operand profile")
  match GoLean.Crypto.Ecdsa.bigIntEqual
      (if profile == 1 || profile == 3 then none else some a)
      (if profile == 2 || profile == 3 then none else some b) with
  | .error _ => return "panic"
  | .ok equal => return toString equal

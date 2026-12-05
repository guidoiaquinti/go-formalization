import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.GenerateFIPS

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected generation profile")
  let generated : Except String Nat := match profile with
    | 1 => .error "reader"
    | 2 => .error "short reader"
    | _ => .ok 4
  let result := GoLean.Crypto.Ecdsa.generateFIPS (profile == 3) false generated fun key =>
    if key == 4 then .ok "converted" else .error "bad key"
  return match result with
  | .error problem => problem
  | .ok value => value

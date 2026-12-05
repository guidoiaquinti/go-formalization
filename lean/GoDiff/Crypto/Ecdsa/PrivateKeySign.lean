import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PrivateKeySign

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [length, random, hash, deterministicStatus, randomizedStatus] := row
    | throw (IO.userError "expected digest length, reader, hash and delegate outcomes")
  let option := if hash < 0 then SignHashOption.absent
    else if hash = 0 then .missingHash else .sized hash.toNat
  let outcome (status : Int) (route : String) : Except String String :=
    match status with
    | 1 => .error "ecdsa: Sign called with nil random and nil opts"
    | 2 => .error "ecdsa: hash cannot be empty"
    | _ => .ok route
  return match privateKeySign length.toNat (random == 1) option
      (outcome deterministicStatus "deterministic") (outcome randomizedStatus "randomized") with
  | .ok route => route
  | .error problem => problem

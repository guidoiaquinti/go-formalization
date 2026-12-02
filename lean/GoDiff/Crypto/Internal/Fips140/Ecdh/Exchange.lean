import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.Exchange

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected exchange profile")
  let parse (input : List (BitVec 8)) : Except String Nat :=
    if input != [4] then .error "wrong point"
    else if profile == 3 then .error "parse"
    else .ok 1
  let multiply (point : Nat) (scalar : List (BitVec 8)) : Except String Nat :=
    if point != 1 || scalar != [1] then .error "wrong multiplication input"
    else if profile == 4 then .error "multiply"
    else .ok 2
  let encode (point : Nat) : Except String (List (BitVec 8)) :=
    if point != 2 then .error "wrong encoding input"
    else if profile == 5 then .error "encode"
    else .ok [42]
  match exchange (if profile == 0 then 1 else 0) 0 (if profile == 1 then 1 else 0)
      (if profile <= 2 then 1 else 65) [1] [4] parse multiply encode with
  | .error message => return message
  | .ok secret => return String.intercalate " " (secret.map (fun b => toString b.toNat))

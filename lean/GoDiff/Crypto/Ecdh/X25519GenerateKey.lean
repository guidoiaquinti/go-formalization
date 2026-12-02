import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.X25519GenerateKey

open GoLean.Crypto.Ecdh

def main : IO Unit := runTuple fun row => do
  let [policy, custom, profile] := row | throw (IO.userError "expected reader profile")
  let readFull (reader : X25519Reader) (size : Nat) : Except String String :=
    if size != 32 then .error "incorrect read size"
    else match reader with
      | .system => .ok "system"
      | .custom => match profile with
        | 0 => .error "EOF"
        | 1 => .error "unexpected EOF"
        | 2 | 3 => .error "injected error"
        | _ => .ok "custom"
  match x25519GenerateKey (policy == 1) (custom == 1) readFull (fun source => .ok s!"key {source}") with
  | .error message => return message
  | .ok key => return key

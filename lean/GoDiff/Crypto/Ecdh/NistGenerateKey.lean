import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.NistGenerateKey

open GoLean.Crypto.Ecdh

def main : IO Unit := runTuple fun row => do
  let [strict, custom, inputDefault, failure] := row |
    throw (IO.userError "expected four profiles")
  let generate (reader : NistGenerationReader) : Except String (String × String) :=
    if failure == 1 then .error "injected error"
    else .ok (match reader with | .system => "system" | .caller => "caller", "public")
  match nistGenerateKey false (strict == 1) (custom == 1) (inputDefault == 1)
      generate (fun _ => .ok ()) (fun _ => .ok ()) (fun _ => .ok ()) with
  | .error message => return message
  | .ok (some (source, publicKey), none) => return s!"{source} {publicKey}"
  | _ => throw (IO.userError "unexpected backend representation")

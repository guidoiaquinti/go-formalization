import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.PrivateKeyECDH

open GoLean.Crypto.Ecdh

def main : IO Unit := runTuple fun row => do
  let [profile, callback] := row | throw (IO.userError "expected key and callback profiles")
  let (localKey, remoteKey) ← match profile with
    | 0 => pure (none, none)
    | 1 => pure (none, some (some 0))
    | 2 => pure (some (some 0), none)
    | 3 => pure (some (some 0), some (some 1))
    | 4 => pure (some none, some (some 0))
    | 5 => pure (some (some 0), some none)
    | 6 => pure (some none, some none)
    | 7 => pure (some (some 0), some (some 0))
    | _ => throw (IO.userError "unexpected key profile")
  match privateKeyECDH localKey remoteKey (fun _ => callback) with
  | (.panic, false) => return "panic"
  | (.refused message, false) => return message
  | (.delegated result, true) => return s!"delegate {result}"
  | _ => throw (IO.userError "unexpected delegation flag")

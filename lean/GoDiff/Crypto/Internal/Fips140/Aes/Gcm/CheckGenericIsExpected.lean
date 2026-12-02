import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.CheckGenericIsExpected
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.CheckGenericIsExpected

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def render : Except String Unit → String
  | .ok () => "ok"
  | .error message => message

def main : IO Unit := runTuple fun row => do
  match row with
  | [mode] =>
    let accelerated := mode == 1
    let gcm := render (checkGenericIsExpected accelerated)
    let aes := render (GoLean.Crypto.Internal.Fips140.Aes.checkGenericIsExpected accelerated)
    return s!"{gcm}|{aes}"
  | _ => throw (IO.userError "expected one GCM implementation flag")

import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.DeriveSubkeys

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def render (keys : List (BitVec 8) × List (BitVec 8)) : String :=
  String.intercalate " " ((keys.1 ++ keys.2).map (fun b => toString b.toNat))

private def renderState (state : Option (Unit × List (BitVec 8) × List (BitVec 8))) : String :=
  (state.map (fun contents => render contents.2)).getD "nil"

def main : IO Unit := runTuple fun row => do
  if row = [-1] then
    let encrypt := fun (_ : Unit) input => input
    let mac := renderState (newCMAC none encrypt)
    let kdf := renderState ((newCounterKDF none encrypt).map CounterKDFState.mac)
    return s!"{mac}|{kdf}"
  let inputs ← row.mapM (wordInput 8)
  if inputs.length != 32 then
    throw (IO.userError "expected two encrypted AES blocks")
  let direct := deriveSubkeys (fun _ => inputs.take 16) []
  let encrypt := fun (_ : Unit) (_ : List (BitVec 8)) => inputs.drop 16
  let mac := renderState (newCMAC (some ()) encrypt)
  let kdf := renderState ((newCounterKDF (some ()) encrypt).map CounterKDFState.mac)
  return s!"{render direct}|{mac}|{kdf}"

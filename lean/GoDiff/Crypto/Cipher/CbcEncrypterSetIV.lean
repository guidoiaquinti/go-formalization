import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.CbcEncrypterSetIV

open GoLean.Crypto.Cipher

private def render (result : Bool × List (BitVec 8)) : String :=
  (if result.1 then "panic|" else "ok|") ++
    String.intercalate "," (result.2.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let size :: bytes := row | throw (IO.userError "expected IV length and bytes")
  let bytes ← bytes.mapM (wordInput 8)
  let current := bytes.take size.toNat
  let input := bytes.drop size.toNat
  return render (cbcEncrypterSetIV current input) ++ ";" ++ render (cbcDecrypterSetIV current input)

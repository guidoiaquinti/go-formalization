import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.ParseSignature

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected DER fixture")
  let pack := fun (bs : List (BitVec 8)) => bs.foldl (fun n b => n * 256 + b.toNat) 0
  match GoLean.Crypto.Ecdsa.parseSignature (← bytes.mapM (wordInput 8)) with
  | none => return "invalid ASN.1"
  | some (r, s) => return s!"{r.length} {pack r} {s.length} {pack s}"

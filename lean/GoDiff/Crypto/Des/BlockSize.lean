import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.BlockSize

def main : IO Unit := runTuple fun row => do
  let present ← match row with
    | [0] => pure false
    | [1] => pure true
    | _ => throw (IO.userError "expected receiver presence")
  let des := GoLean.Crypto.Des.desCipherBlockSize present
  let tripleDES := GoLean.Crypto.Des.tripleDESCipherBlockSize present
  return s!"{des}|{tripleDES}"

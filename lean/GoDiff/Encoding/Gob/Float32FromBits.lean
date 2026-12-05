import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.Float32FromBits

def main : IO Unit := runTuple fun row => do
  let [word, errorToken] := row | throw (IO.userError "expected one unsigned word and error token")
  match GoLean.Encoding.Gob.float32FromBits (← wordInput 64 word) errorToken with
  | .value bits => return toString bits.toNat
  | .overflow token => return s!"overflow {token}"

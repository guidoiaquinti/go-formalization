import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.NewCipher

private def renderKey (key : List (BitVec 8)) : String :=
  String.intercalate " " (key.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected enforcement mode")
  let key ← bytes.mapM (wordInput 8)
  let enforced := mode == 1
  let single := match GoLean.Crypto.Des.newCipher enforced key with
    | .prohibited => "prohibited"
    | .invalidSize size => s!"size {size}"
    | .initialized accepted => s!"initialized {renderKey accepted}"
  let triple := match GoLean.Crypto.Des.newTripleDESCipher enforced key with
    | .prohibited => "prohibited"
    | .invalidSize size => s!"size {size}"
    | .initialized first second third =>
      s!"initialized {renderKey first}/{renderKey second}/{renderKey third}"
  return s!"{single}|{triple}"

import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AsGoVersion

open GoLean.Go.Types.AsGoVersion

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "missing version input length")
  return "lang:" ++ String.ofList ((asGoVersion (bytes.map Int.toNat)).map Char.ofNat)

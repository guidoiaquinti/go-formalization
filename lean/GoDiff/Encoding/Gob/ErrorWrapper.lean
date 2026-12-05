import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.ErrorWrapper

def main : IO Unit := runTuple fun row => do
  let [token] := row | throw (IO.userError "expected one error token")
  match GoLean.Encoding.Gob.gobErrorPanic token with
  | .returned => return "returned"
  | .panicked wrapped => return s!"gobError {wrapped.err}"

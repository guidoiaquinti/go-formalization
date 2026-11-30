import GoLean.Math.Big.ByteReader
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.ByteReader

def main : IO Unit := runTuple fun row => do
  let [codepoint,size,readError,unreadError] := row
    | throw (IO.userError "expected scanner callback results")
  let message := fun code => if code == 0 then none else some (if code == 1 then "EOF" else "scanner error")
  let (byte,err) := readByte codepoint.toNat size.toNat (message readError)
  return s!"{byte}|{err.getD ""}|{(unreadByte (message unreadError)).getD ""}"

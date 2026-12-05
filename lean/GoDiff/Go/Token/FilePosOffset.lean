import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FilePosOffset

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [width, base, size, offset, pos] := row | throw (IO.userError "expected file conversion fixture")
  return s!"{filePos base size offset} {fileOffset width.toNat base size pos}"

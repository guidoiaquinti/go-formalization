import GoLean.Go.Doc.Comment.URLBytes
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun fields => do
  let [c] := fields | throw (IO.userError "expected one byte")
  let byte ← wordInput 8 c
  return s!"{isHost byte} {isPunct byte} {isPath byte}"

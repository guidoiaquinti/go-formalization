import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewOffsetWriter

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let [base, current, delta, whence] := row | throw (IO.userError "expected seek profile")
  let state := { newOffsetWriter () base with offset := current }
  return match offsetWriterSeek state delta whence with
  | .error problem => s!"{problem} 0 {current}"
  | .ok (position, next) => s!"ok {position} {next}"

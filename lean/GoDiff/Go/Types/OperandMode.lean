import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandMode

open GoLean.Go.Types.OperandMode

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [-1] => pure none
    | [stored] => some <$> wordInput 8 stored
    | _ => throw (IO.userError "expected one operand mode or nil sentinel")
  let gotMode := match mode receiver with
    | .error () => "panic"
    | .ok byte => toString byte.toNat
  let gotValid := match isValid receiver with
    | .error () => "panic"
    | .ok valid => toString valid
  return s!"{gotMode} {gotValid}"

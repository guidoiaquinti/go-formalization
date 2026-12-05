import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.SyntaxError

def main : IO Unit := runTuple fun row => do
  let present :: offset :: bytes := row | throw (IO.userError "expected receiver flag and offset")
  let message ← bytes.mapM (wordInput 8)
  let receiver := if present == 0 then none else some (offset, message)
  match GoLean.Go.Build.Constraint.syntaxError receiver with
  | .error _ => return "panic"
  | .ok result => return String.intercalate " " ("ok" :: result.map (fun b => toString b.toNat))

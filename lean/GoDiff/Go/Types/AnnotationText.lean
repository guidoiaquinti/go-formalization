import GoLean.Go.Types.AnnotationText
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.AnnotationText

def main : IO Unit := runTuple fun row => do
  let op :: args := row | throw (IO.userError "missing annotation text operation")
  let result ← match op, args with
    | 0, bytes => pure (stripAnnotations (bytes.map Int.toNat))
    | 1, [value] => pure (subscript value.toNat.toUInt64)
    | _, _ => throw (IO.userError "invalid annotation text input")
  return String.intercalate "," (result.map toString)

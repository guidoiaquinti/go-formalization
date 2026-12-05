import GoLean.Go.Doc.ReaderHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc

def main : IO Unit := runTuple fun fields => do
  let mode :: flag :: bytes := fields | throw (IO.userError "expected operation, flag and bytes")
  let bytes ← bytes.mapM (wordInput 8)
  let bytes := bytes.map BitVec.toNat
  match mode, flag with
  | 0, 0 => pure ("bytes" ++ String.join ((clean bytes).map fun b => s!" {b}"))
  | 1, _ => pure (toString (readerIsPredeclared bytes (flag == 1)))
  | 2, _ => pure (toString (readerIsVisible flag bytes))
  | _, _ => throw (IO.userError "invalid reader operation or flag")

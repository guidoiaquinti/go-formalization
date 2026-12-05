import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ImportPath

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun row => do
  let width :: byte :: path := row | throw (IO.userError "expected word width, byte, path")
  if width != 32 && width != 64 then throw (IO.userError "invalid word width")
  let b ← wordInput 8 byte
  let path ← path.mapM (wordInput 8)
  return s!"{importPathOK b} {validImportPathElem path} {validImportPath width.toNat path}"

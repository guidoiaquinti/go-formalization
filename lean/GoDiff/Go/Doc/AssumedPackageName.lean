import GoLean.Go.Doc.AssumedPackageName
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let width :: bytes := fields | throw (IO.userError "expected native width and path bytes")
  let bytes ← bytes.mapM (wordInput 8)
  let result := GoLean.Go.Doc.assumedPackageName width.toNat bytes
  pure ("bytes" ++ String.join (result.map fun b => s!" {b.toNat}"))

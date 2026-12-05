import GoLean.Go.Doc.NameParts
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun fields => do
  let 0 :: fields := fields | throw (IO.userError "expected zero marker and name bytes")
  let bytes ← fields.mapM (wordInput 8)
  let name := bytes.map (fun b => UInt8.ofNat b.toNat)
  let render := fun output : List UInt8 => String.intercalate "," (output.map (fun b => toString b.toNat))
  return render (GoLean.Go.Doc.removeStar name) ++ "|" ++ render (GoLean.Go.Doc.nameWithoutInst name)

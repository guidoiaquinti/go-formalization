import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadDoc

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let receiver :: textOK :: size :: bytes := row | throw (IO.userError "missing readDoc input")
  if size < 0 || bytes.length < size.toNat then throw (IO.userError "invalid documentation length")
  let old ← (bytes.take size.toNat).mapM (wordInput 8)
  let text ← (bytes.drop size.toNat).mapM (wordInput 8)
  let old := if receiver == 0 then none else some (old.map BitVec.toNat)
  let text := if textOK == 0 then .error () else .ok (text.map BitVec.toNat)
  match readDoc old text with
  | .error () => return "panic"
  | .ok bytes => return "doc:" ++ String.intercalate "," (bytes.map toString)

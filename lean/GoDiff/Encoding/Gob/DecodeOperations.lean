import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeOperations

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let kind :: bytes := row | throw (IO.userError "incomplete decoder operation")
  let payload := bytes.map Int.toNat
  let store := (decoderDecOpFor kind.toNat).bind (fun op => runDecoderOperation op payload)
  let discard := (decoderDecIgnoreOpFor kind.toNat).bind (fun op => runDecoderOperation op payload)
  let values := match store with
    | none => "unsupported"
    | some (vs, left) => String.intercalate "," (vs.map toString) ++ s!":{left}"
  return values ++ "|" ++ ((discard.map (fun (_,left) => toString left)).getD "undefined")

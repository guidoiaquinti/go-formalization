import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.DocLinkURL

open GoLean.Go.Doc.Comment

private def render (bytes : List UInt8) : String :=
  String.join (bytes.map fun byte => " " ++ toString byte.toNat)

def main : IO Unit := runTuple fun row => do
  let mode :: hasLink :: nb :: np :: nr :: raw := row |
    throw (IO.userError "expected printer mode, link flag, field lengths and bytes")
  let nb := nb.toNat
  let np := np.toNat
  let nr := nr.toNat
  let bytes ← raw.mapM fun i => return UInt8.ofNat (← wordInput 8 i).toNat
  let base := bytes.take nb
  let path := (bytes.drop nb).take np
  let receiver := (bytes.drop (nb + np)).take nr
  let name := bytes.drop (nb + np + nr)
  let link := if hasLink == 1 then some (LinkTarget.mk path receiver name) else none
  let callback := match mode with
    | 2 => some fun _ => some []
    | 3 => some fun arg => some (arg.elim [78] fun target =>
        [76] ++ target.importPath ++ [0] ++ target.receiver ++ [0] ++ target.name)
    | 4 => some fun _ => none
    | _ => none
  let printer := if mode == 0 then none else some (DocLinkPrinter.mk base callback)
  let (called, outcome) := docLinkURL printer link
  let tag := if called then "call" else "skip"
  return tag ++ outcome.elim " panic" (fun found => " ok" ++ render found)

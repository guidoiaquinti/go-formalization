import GoLean.Html.Template.MarkupTransitions
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.ContextMetadata (Context)
open GoLean.Html.Template.MarkupTransitions

private def wire (r : Result) : String :=
  let c := r.context
  let b := c.braceDepth.map (fun d => "x" ++ String.intercalate "," (d.map toString)) |>.getD "-"
  let msg := String.intercalate "," (r.diagnostic.map toString)
  s!"{c.state.toNat},{c.delim.toNat},{c.urlPart.toNat},{c.jsCtx.toNat},{c.attr.toNat}," ++
    s!"{c.element.toNat},{c.errorIdentity.getD 0},{c.nodeIdentity.getD 0},{r.used}:{b}:{msg}"

private def render : Except String Result → String
  | .ok result => wire result
  | .error err => "panic:" ++ err

def main : IO Unit := runTuple fun row => do
  let state :: delim :: url :: js :: attr :: element :: err :: node :: depth :: raw := row
    | throw (IO.userError "expected markup transition fixture")
  let byte (n : Int) : BitVec 8 := BitVec.ofNat 8 n.toNat
  let c : Context := ⟨byte state, byte delim, byte url, byte js,
    if depth < 0 then none else some (if depth == 0 then [] else [depth, -depth]),
    byte attr, byte element, if err == 0 then none else some 1, "",
    if node == 0 then none else some 1⟩
  let s := raw.map Int.toNat
  return String.intercalate "|" <| ([
    .ok (tText c s), tTag c s, .ok (tAttrName c s), .ok (tAfterName c s), tBeforeValue c s,
    .ok (tHTMLCmt c s), tSpecialTagEnd c s, .ok (tAttr c s), .ok (tURL c s),
    tBlockCmt c s, tLineCmt c s, .ok (tError c s), .ok (tMetaContent c s), .ok (tMetaContentURL c s)]).map render

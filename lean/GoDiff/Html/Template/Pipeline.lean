import GoLean.Html.Template.Pipeline
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.Pipeline
open GoLean.Html.Template.ContextMetadata (Context)

private def names : Array String := #[
  "html","urlquery","_html_template_attrescaper","_html_template_htmlescaper",
  "_html_template_rcdataescaper","_html_template_urlescaper","_html_template_urlnormalizer",
  "_html_template_commentescaper","_html_template_cssescaper","_html_template_jsregexpescaper",
  "_html_template_jsstrescaper","_html_template_jstmpllitescaper","_html_template_cssvaluefilter",
  "_eval_args_","quote","日本語","", "a / b"]

private def label (i : Int) : String := names[i.toNat]?.getD s!"user_{i}"

private def nodes (cells : List Int) : List Command :=
  cells.toArray.toList.zipIdx |>.map fun (word,i) =>
    let primary := { identifier := word ≥ 0, name := label word.natAbs, position := Int.ofNat (3*i+2) : Argument }
    let tail := if word.natAbs % 3 == 0 then [⟨false,"arg",Int.ofNat (3*i+3)⟩] else []
    ⟨Int.ofNat (7*i+1), primary :: tail⟩

private def describeArgument (a : Argument) : String :=
  s!"{if a.identifier then 1 else 0}:{a.position}:{a.name}"

private def describe (cmds : List Command) : String :=
  String.intercalate ";" (cmds.map fun c =>
    s!"{c.position}/" ++ String.intercalate "," (c.arguments.map describeArgument))

private def describeContext (c : Context) : String :=
  String.intercalate "," ([c.state,c.delim,c.urlPart,c.jsCtx,c.attr,c.element].map fun w => toString w.toNat)
  ++ s!"|{c.braceDepth.getD []}|{c.errorIdentity.getD 0}|{c.nodeIdentity.getD 0}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,a,b] => return s!"{normalizeEscFn (label a)}|{normalizeEscFn (label b)}|{escFnsEq (label a) (label b)}"
  | [1,word,pos] => return describe [newIdentCmd (label word) pos]
  | 2 :: next :: existing =>
    return describe (appendCmd (nodes existing) ((nodes [next]).head!))
  | 3 :: pos :: length :: raw =>
    let (out, adjusted) := ensurePipelineContains (nodes (raw.take length.toNat))
      ((raw.drop length.toNat).map label) pos
    return describe out ++ "|" ++ String.intercalate "," adjusted
  | [4,state,attr,delim,url,js,el,error,node,depth] =>
    let bytes := fun n : Int => BitVec.ofNat 8 n.toNat
    let c : Context := ⟨bytes state,bytes delim,bytes url,bytes js,some [depth],bytes attr,bytes el,
      some error.toNat,"sentinel",some node.toNat⟩
    return (nudge c).map describeContext |>.getD "panic"
  | _ => throw (IO.userError "expected pipeline fixture")

import GoLean.Html.Template.MarkupTransitions

namespace GoLean.Html.Template.Pipeline

open ContextMetadata (Context)

/-- Go 1.27.0 html/template/escape.go:352–389. -/
def normalizeEscFn : String → String
  | "_html_template_attrescaper" | "_html_template_htmlescaper" | "_html_template_rcdataescaper" => "html"
  | "_html_template_urlescaper" | "_html_template_urlnormalizer" => "urlquery"
  | name => name

/-- Go 1.27.0 html/template/escape.go:377. -/
def escFnsEq (a b : String) : Bool := normalizeEscFn a == normalizeEscFn b

structure Argument where
  identifier : Bool
  name : String
  position : Int
  deriving Inhabited, DecidableEq

structure Command where
  position : Int
  arguments : List Argument
  deriving Inhabited, DecidableEq

private def name (cmd : Command) : Option String := do
  let first ← cmd.arguments.head?
  if first.identifier then some first.name else none

private def redundant (previous next : String) : Bool :=
  if previous == "_html_template_commentescaper" then
    next == "_html_template_attrescaper" || next == "_html_template_htmlescaper"
  else if ["_html_template_cssescaper", "_html_template_jsregexpescaper", "_html_template_jsstrescaper",
    "_html_template_jstmpllitescaper"].contains previous then next == "_html_template_attrescaper"
  else previous == "_html_template_urlescaper" && next == "_html_template_urlnormalizer"

/-- Go 1.27.0 html/template/escape.go:416. Models the visible nodes of
nonempty-argument commands. -/
def appendCmd (cmds : List Command) (cmd : Command) : List Command :=
  match cmds.getLast?.bind name, name cmd with
  | some a, some b => if redundant a b then cmds else cmds ++ [cmd]
  | _, _ => cmds ++ [cmd]

/-- Go 1.27.0 html/template/escape.go:428. The new command position is zero
while the identifier retains the supplied byte position. -/
def newIdentCmd (identifier : String) (position : Int) : Command :=
  ⟨0,[⟨true,identifier,position⟩]⟩

private def predefined (cmd : Command) : Option String :=
  (name cmd).filter fun n => n == "html" || n == "urlquery"

private def splitCall (commands : List Command) (identifier : String) (position : Int) :
    List Command :=
  match commands with
  | [⟨pos, first :: second :: rest⟩] =>
    appendCmd [⟨pos,{ first with name := "_eval_args_" } :: second :: rest⟩]
      (newIdentCmd identifier position)
  | other => other

/-- Go 1.27.0 html/template/escape.go:285. Returns both rewritten commands
and the mutated requested escaper list. -/
def ensurePipelineContains (commands : List Command) (escapers : List String)
    (position : Int) : List Command × List String :=
  if escapers.isEmpty then (commands,escapers)
  else
    let (kept, requested) :=
      match commands.getLast?.bind predefined with
      | none => (commands,escapers)
      | some esc =>
        let rewritten := splitCall commands esc position
        let matching := escapers.any (escFnsEq esc)
        (if matching then rewritten.take (rewritten.length-1) else rewritten,
         escapers.map fun s => if escFnsEq esc s then esc else s)
    let inserted := kept.filterMap (fun cmd => (name cmd).map normalizeEscFn)
    let appended := requested.foldl (fun cmds esc =>
      if inserted.contains (normalizeEscFn esc) then cmds
      else appendCmd cmds (newIdentCmd esc position)) kept
    (appended,requested)

/-- Go 1.27.0 html/template/escape.go:453. The unsupported attribute index
in a before-value state represents the Go bounds panic. -/
def nudge (c : Context) : Option Context :=
  match c.state.toNat with
  | 1 => some { c with state := 2 }
  | 3 => some { c with state := 2,attr := 0 }
  | 4 => (MarkupTransitions.attrStartState c.attr).map fun state =>
    { c with state,delim := 3,attr := 0 }
  | _ => some c

theorem normalizeEscFn_attribute : normalizeEscFn "_html_template_attrescaper" = "html" := rfl

theorem escFnsEq_query : escFnsEq "urlquery" "_html_template_urlnormalizer" = true := rfl

theorem newIdentCmd_positions (identifier : String) (position : Int) :
    (newIdentCmd identifier position).position = 0 ∧
    (newIdentCmd identifier position).arguments = [⟨true,identifier,position⟩] :=
  ⟨rfl,rfl⟩

theorem appendCmd_commentAttribute (before after : Int) :
    appendCmd [newIdentCmd "_html_template_commentescaper" before]
      (newIdentCmd "_html_template_attrescaper" after) =
      [newIdentCmd "_html_template_commentescaper" before] := rfl

theorem ensurePipelineContains_noEscapers (cmds : List Command) (pos : Int) :
    ensurePipelineContains cmds [] pos = (cmds,[]) := rfl

theorem nudge_beforeURL (c : Context) (hState : c.state = 4) (hAttr : c.attr = 4) :
    nudge c = some { c with state := 8,delim := 3,attr := 0 } := by
  unfold nudge
  rw [hState,hAttr]
  rfl

end GoLean.Html.Template.Pipeline

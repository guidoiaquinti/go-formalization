import GoLean.Html.Template.Pipeline

namespace GoLean.Html.Template

open ContextMetadata (Context isComment)

/-- Go 1.27.0 html/template/escape.go:172–286. The optional list
represents the edit queued for the action. Duplicate insertion is delegated. -/
def escapeAction (c : Context) (declares : Bool) (commands : List String)
    (metaFilter : Bool) : Except String (Context × Option (List String)) := do
  if declares then return (c, none)
  let some c := Pipeline.nudge c | throw "bounds"
  let predefined (name : String) := name == "html" || name == "urlquery"
  if (commands.take (commands.length - 1)).any predefined ||
     (c.state == 7 && c.delim == 3 && commands.contains "html") then
    throw "predefined"
  if c.state == 27 then return (c, none)
  let base ← if [8, 20, 21, 22, 23, 24].contains c.state.toNat then
    let normalizer := if c.state == 20 || c.state == 21 then "cssescaper" else "urlnormalizer"
    match c.urlPart.toNat with
    | 0 => pure ["urlfilter", normalizer]
    | 1 => pure [normalizer]
    | 2 => pure ["urlescaper"]
    | 3 => throw "ambiguous"
    | _ => throw "url part"
  else
    match c.state.toNat with
    | 29 => pure (if metaFilter then ["urlfilter"] else [])
    | 10 => pure ["jsvalescaper"]
    | 11 | 12 => pure ["jsstrescaper"]
    | 13 => pure ["jstmpllitescaper"]
    | 14 => pure ["jsregexpescaper"]
    | 19 => pure ["cssvaluefilter"]
    | 0 => pure ["htmlescaper"]
    | 6 => pure ["rcdataescaper"]
    | 7 | 28 => pure []
    | 1 | 2 => pure ["htmlnamefilter"]
    | 9 => pure ["srcsetescaper"]
    | _ => if isComment c.state then pure ["commentescaper"] else throw "state"
  let c := if c.state == 10 then {c with jsCtx := 1} else c
  let suffix := if c.delim == 0 then [] else if c.delim == 3 then ["nospaceescaper"] else ["attrescaper"]
  return (c, some ((base ++ suffix).map ("_html_template_" ++ ·)))

theorem escapeAction_declaration (c : Context) (commands : List String) (metaFilter : Bool) :
    escapeAction c true commands metaFilter = .ok (c, none) := rfl

theorem escapeAction_unquotedHTML :
    escapeAction {state := 7, delim := 3} false ["html"] true = .error "predefined" := rfl

theorem escapeAction_ambiguousURL :
    escapeAction {state := 8, delim := 1, urlPart := 3} false [""] true =
      .error "ambiguous" := rfl

theorem escapeAction_jsValue :
    escapeAction {state := 10} false [""] true =
      .ok ({state := 10, jsCtx := 1}, some ["_html_template_jsvalescaper"]) := rfl

end GoLean.Html.Template

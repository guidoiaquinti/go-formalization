import GoLean.Html.Template.MarkupTransitions

namespace GoLean.Html.Template

open ContextMetadata (Context)
open MarkupTransitions (Result tSpecialTagEnd)

/-- Go 1.27.0 html/template/escape.go:836–894. The attribute traversal
callback handles HTML entity decoding and repeated state transitions. -/
def contextAfterText (step : Context → List Nat → Result)
    (walkAttribute : Context → List Nat → Context) (c : Context) (bytes : List Nat) :
    Except String Result := do
  if c.delim == 0 then
    let endTag ← tSpecialTagEnd c bytes
    return if endTag.used == 0 then endTag else step c (bytes.take endTag.used)
  else
    let delimiters := if c.delim == 1 then [34] else if c.delim == 2 then [39]
      else [32, 9, 10, 12, 13, 62]
    let value := bytes.takeWhile (fun b => !delimiters.contains b)
    if c.delim == 3 && value.any (fun b => [34, 39, 60, 61, 96].contains b) then
      throw "bad HTML"
    else if value.length == bytes.length then
      return ⟨walkAttribute c bytes, bytes.length, []⟩
    else
      let element := if c.state == 7 && c.element == 1 && c.attr == 2 &&
        !JSContext.isJSType value then 0 else c.element
      return ⟨{state := 1, element}, value.length + (if c.delim == 3 then 0 else 1), []⟩

theorem contextAfterText_unquotedEnd (step : Context → List Nat → Result)
    (walk : Context → List Nat → Context) :
    contextAfterText step walk {state := 7, delim := 3} [97, 98, 99, 62] =
      .ok ⟨{state := 1}, 3, []⟩ := rfl

theorem contextAfterText_badUnquoted (step : Context → List Nat → Result)
    (walk : Context → List Nat → Context) :
    contextAfterText step walk {state := 7, delim := 3} [97, 61, 98, 62] =
      .error "bad HTML" := rfl

theorem contextAfterText_openURL (step : Context → List Nat → Result)
    (walk : Context → List Nat → Context) :
    contextAfterText step walk {state := 8, delim := 1} [97, 98, 99, 63] =
      .ok ⟨walk {state := 8, delim := 1} [97, 98, 99, 63], 4, []⟩ := rfl

end GoLean.Html.Template

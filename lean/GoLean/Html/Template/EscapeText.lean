import GoLean.Html.Template.ContextMetadata
import GoLean.Html.Template.HTMLLexical

namespace GoLean.Html.Template

open ContextMetadata (Context isComment isInScriptLiteral)

private def upper (b : Nat) : Nat := if 97 ≤ b && b ≤ 122 then b - 32 else b

/-- Go 1.27.0 html/template/escape.go:759–833. The traversal supplies the
successive contexts and byte counts from contextAfterText. Offsets refer to
the original input until the final edit is queued. -/
def escapeText (start : Context) (s : List Nat) (steps : List (Context × Nat)) :
    Except String (Context × Option (List Nat)) := do
  let (c, i, written, buffer) ← steps.foldlM (fun (c, i, written, buffer) (next, used) => do
    let stop := i + used
    if used == 0 && c.state == next.state then throw "no progress"
    let (written, buffer) :=
      if c.state == 0 || c.state == 6 then
        let offsets := (List.range used).map (i + ·)
        let endAt := if c.state == next.state then stop
          else (offsets.reverse.find? (fun j => s[j]? == some 60)).getD stop
        offsets.foldl (fun (w, out) j =>
          if j < endAt && s[j]? == some 60 &&
              ((s.drop j).take 9).map upper != [60, 33, 68, 79, 67, 84, 89, 80, 69] then
            (j + 1, out ++ (s.drop w).take (j - w) ++ [38, 108, 116, 59])
          else (w, out)) (written, buffer)
      else if isComment c.state && c.delim == 0 then
        let comment := (s.drop written).take (stop - written)
        let hasLine := comment.contains 10 || comment.contains 13 ||
          (List.range comment.length).any (fun j =>
            (comment.drop j).take 3 == [226, 128, 168] ||
            (comment.drop j).take 3 == [226, 128, 169])
        let replacement := if c.state == 15 then [if hasLine then 10 else 32]
          else if c.state == 25 then [32] else []
        (stop, buffer ++ replacement)
      else (written, buffer)
    let (written, buffer) :=
      if c.state != next.state && isComment next.state && next.delim == 0 then
        let width := if next.state == 5 || next.state == 17 then 4
          else if next.state == 18 then 3 else 2
        (stop, buffer ++ (s.drop written).take (stop - width - written))
      else (written, buffer)
    let piece := (s.drop i).take used
    if isInScriptLiteral c.state && HTMLLexical.containsSpecialScriptTag piece then
      return (next, stop, stop, buffer ++ (s.drop written).take (i - written) ++
        HTMLLexical.escapeSpecialScriptTags piece)
    else return (next, stop, written, buffer)) (start, 0, 0, [])
  if i != s.length then throw "incomplete traversal"
  if written == 0 || c.state == 27 then return (c, none)
  return (c, some (buffer ++ if isComment c.state && c.delim == 0 then [] else s.drop written))

theorem escapeText_literalLessThan :
    escapeText {} [97, 32, 60, 32, 98] [({}, 5)] =
      .ok ({}, some [97, 32, 38, 108, 116, 59, 32, 98]) := rfl

theorem escapeText_jsCommentNewline :
    escapeText {state := 15} [120, 10, 42, 47] [({state := 10}, 4)] =
      .ok ({state := 10}, some [10]) := rfl

theorem escapeText_openCSSComment :
    escapeText {state := 25} [117, 110, 102, 105, 110, 105, 115, 104, 101, 100]
      [({state := 25}, 10)] = .ok ({state := 25}, some [32]) := rfl

end GoLean.Html.Template

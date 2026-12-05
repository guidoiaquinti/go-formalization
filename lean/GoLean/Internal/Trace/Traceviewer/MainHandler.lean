import GoLean.Internal.Trace.Traceviewer.ViewOptions
import GoLean.Html.Template.HtmlEscape

namespace GoLean.Internal.Trace.Traceviewer

structure MainView where
  kind : String
  ranges : List (String × Int × Int)

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def escaped (input : List Nat) : String :=
  String.fromUTF8! ⟨(GoLean.Html.Template.htmlEscapeString input).map UInt8.ofNat |>.toArray⟩

private def mainViewLinks (v : MainView) : List String :=
  let anchor := fun (url : List Nat) (label : String) =>
    s!"<li><a href=\"{escaped url}\">View trace by {label}</a></li>"
  match v.ranges with
  | [] => [anchor ((viewUrl (bytes v.kind) [] (-1)).getD []) v.kind]
  | ranges => ranges.map fun (name, start, stop) =>
    anchor (rangeUrl (bytes v.kind) start stop) (v.kind ++ " (" ++ escaped (bytes name) ++ ")")

/-- Dynamic timeline section of Go 1.27.0 traceviewer/http.go:15–22, 72–91.
The caller supplies one of the two builtin view kinds. -/
def mainHandler (views : List MainView) : Bool × List String :=
  let splitNote := match views with
    | [] => false
    | first :: _ => !first.ranges.isEmpty
  (splitNote, views.flatMap mainViewLinks)

theorem mainHandler_empty : mainHandler [] = (false, []) := rfl

theorem mainHandler_noSplitNote (first : MainView) (rest : List MainView)
    (noRanges : first.ranges = []) : (mainHandler (first :: rest)).1 = false := by
  simp [mainHandler, noRanges]

end GoLean.Internal.Trace.Traceviewer

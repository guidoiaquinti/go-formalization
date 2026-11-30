import GoLean.Html.Template.HtmlEscape
import GoLean.Html.Template.JSEscape
import GoLean.Net.Url.Escape

namespace GoLean.Html.Template.Escapers

inductive Arg where
  | text (bytes : List Nat)
  | number (value : Int)
  | boolean (value : Bool)
  | missing
  | textPointer (bytes : List Nat)
  | nilPointer
  | stringer (bytes : List Nat)
  | panickingStringer
  deriving Repr, DecidableEq

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def normalize : Arg → Arg
  | .missing => .text (bytes "<no value>")
  | .textPointer value => .text value
  | arg => arg

private def isString : Arg → Bool
  | .text _ => true
  | _ => false

private def printable : Arg → List Nat
  | .text value | .textPointer value | .stringer value => value
  | .number value => bytes (toString value)
  | .boolean value => bytes (toString value)
  | .missing => bytes "<no value>"
  | .nilPointer => bytes "<nil>"
  | .panickingStringer => bytes "%!v(PANIC=String method: fixture)"

private def callsStringer : Arg → Bool
  | .stringer _ | .panickingStringer => true
  | _ => false

private def fields : List Arg → Option Bool → List Nat
  | [], _ => []
  | arg :: rest, previous =>
    let current := isString arg
    let gap := if previous == some false && !current then [32] else []
    gap ++ printable arg ++ fields rest (some current)

structure Evaluation where
  text : List Nat
  args : List Arg
  stringerCalls : List Nat
  deriving DecidableEq

/-- Go 1.27.0 text/template/funcs.go:750–774, exec.go:1115–1132
and fmt/print.go:1185–1198, projected to the listed argument types. -/
def evaluateArgs (args : List Arg) : Evaluation :=
  match args with
  | [.text value] => ⟨value, args, []⟩
  | _ =>
    let normalized := args.map normalize
    let calls := (List.range args.length).filter fun i =>
      (normalized[i]?.map callsStringer).getD false
    ⟨fields normalized none, normalized, calls⟩

/-- Go 1.27.0 html/template/escape.go:987–989. -/
def htmlEscaper (args : List Arg) : List Nat :=
  htmlEscapeString (evaluateArgs args).text

/-- Go 1.27.0 html/template/escape.go:1003–1005. -/
def jsEscaper (args : List Arg) : List Nat :=
  jsEscapeString (evaluateArgs args).text

/-- Go 1.27.0 html/template/escape.go:1009–1011. -/
def urlQueryEscaper (args : List Arg) : List Nat :=
  (GoLean.Net.Url.queryEscape ((evaluateArgs args).text.map (BitVec.ofNat 8))).map BitVec.toNat

theorem htmlEscaper_textPointer (value : List Nat) :
    htmlEscaper [.textPointer value] = htmlEscapeString value := by
  simp [htmlEscaper, evaluateArgs, normalize, fields, isString, printable]

theorem jsEscaper_adjacentText (left right : List Nat) :
    jsEscaper [.text left, .text right] = jsEscapeString (left ++ right) := by
  simp [jsEscaper, evaluateArgs, normalize, fields, isString, printable]

theorem urlQueryEscaper_missing :
    urlQueryEscaper [.missing] = bytes "%3Cno+value%3E" := rfl

end GoLean.Html.Template.Escapers

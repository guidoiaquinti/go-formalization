import GoLean.Net.Url.Values

namespace GoLean.Internal.Trace.Traceviewer

open GoLean.Net.Url

/-- Go 1.27.0, src/internal/trace/traceviewer/http.go:278–288.
The input is the result of ParseForm. The caller supplies the text surrounding its single parameter marker. -/
def traceHandler (before after : String) (form : Except String Values) : Nat × String :=
  match form with
  | .error message => (500, message ++ "\n")
  | .ok values =>
    let params := String.fromUTF8! ⟨(valuesEncode values).map (fun b => b.toNat.toUInt8) |>.toArray⟩
    (200, before ++ params ++ after)

theorem traceHandler_parseError (before after message : String) :
    traceHandler before after (.error message) = (500, message ++ "\n") := rfl

theorem traceHandler_emptyForm :
    traceHandler "/jsontrace?" "" (.ok none) = (200, "/jsontrace?") := by
  simp [traceHandler, valuesEncode_nil]
  rfl

end GoLean.Internal.Trace.Traceviewer

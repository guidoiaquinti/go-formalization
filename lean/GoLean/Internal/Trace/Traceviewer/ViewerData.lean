import GoLean.Internal.Trace.Traceviewer.StackFrames

namespace GoLean.Internal.Trace.Traceviewer

structure ViewerFrame where
  key : String
  parent : Int
  encoded : String

structure ViewerEvent where
  encoded : String
  stack : Int
  endStack : Int
  required : Bool

private def included (start stop : Int) (event : ViewerEvent) (index : Nat) : Bool :=
  event.required || decide (start ≤ Int.ofNat index ∧ Int.ofNat index ≤ stop)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:27–74.
JSON encoding is supplied for events, the time unit, and frames. Frame
entries are supplied in the order used by Go's JSON map encoder. -/
def viewerDataTraceConsumer (start stop : Int) (unit : Option String)
    (frames : List ViewerFrame) (events : List ViewerEvent) : String :=
  let selected := events.zipIdx.filterMap fun (event, i) =>
    if included start stop event i then some event else none
  let lookup := fun key => (frames.find? (fun frame => frame.key == key)).map ViewerFrame.parent
  let used := selected.flatMap fun event =>
    walkStackFrames lookup frames.length event.stack ++
      walkStackFrames lookup frames.length event.endStack
  let frameEntries := frames.filterMap fun frame =>
    if used.any (fun id => toString id == frame.key) then
      some ("\"" ++ frame.key ++ "\":" ++ frame.encoded)
    else none
  let header := match unit with
    | none => ""
    | some json => "\"displayTimeUnit\":" ++ json ++ "\n,"
  let eventText := if selected.isEmpty then "" else
    "\"traceEvents\": [" ++ String.intercalate "," (selected.map (fun event => event.encoded ++ "\n"))
  "{" ++ header ++ eventText ++ "], \"stackFrames\":{" ++ String.intercalate "," frameEntries ++ "}\n}"

theorem viewerDataTraceConsumer_noEvents (start stop : Int) (frames : List ViewerFrame) :
    viewerDataTraceConsumer start stop none frames [] = "{], \"stackFrames\":{}\n}" := by
  have noEntries : frames.filterMap (fun _ => (none : Option String)) = [] := by
    induction frames <;> simp_all
  simp [viewerDataTraceConsumer, noEntries]

end GoLean.Internal.Trace.Traceviewer

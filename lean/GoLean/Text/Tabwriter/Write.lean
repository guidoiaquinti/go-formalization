import GoLean.Text.Tabwriter.Flush
import GoLean.Text.Tabwriter.StartEscape

namespace GoLean.Text.Tabwriter

structure WriteConfig where
  stripEscape : Bool
  filterHTML : Bool
  formatting : FormatConfig

structure WriteState where
  buffer : List Nat
  pos : Nat
  current : Cell
  closer : Nat
  lines : List (List FormatCell)

structure WriteOutcome where
  count : Nat
  code : Nat
  state : WriteState
  calls : List (List Nat)

def initialWriteState : WriteState := ⟨[], 0, ⟨0, 0, false⟩, 0, [[]]⟩

private def appendText (bits : Nat) (state : WriteState) (text : List Nat) : WriteState :=
  let (buffer, current) := appendCell bits state.buffer text state.current
  { state with buffer, current }

private def countWidth (bits : Nat) (state : WriteState) : WriteState :=
  match updateWidth bits ⟨state.current.width, state.pos, state.closer⟩ state.buffer with
  | none => state
  | some updated =>
    let current := { state.current with width := updated.width }
    { state with pos := updated.pos.toNat, current }

private def closeEscape (bits : Nat) (config : WriteConfig) (state : WriteState) : WriteState :=
  match endEscape bits config.stripEscape ⟨state.current.width, state.pos, state.closer⟩ state.buffer with
  | none => state
  | some updated =>
    let current := { state.current with width := updated.width }
    { state with pos := updated.pos.toNat, closer := updated.closer, current }

private def finishCell (state : WriteState) (hard : Bool) : WriteState × Nat :=
  let stored : FormatCell := ⟨⟨state.current.size.toNat, state.current.width.toNat⟩, hard⟩
  let line := state.lines.getLast?.getD [] ++ [stored]
  ({ state with current := ⟨0, 0, false⟩, lines := state.lines.dropLast ++ [line] }, line.length)

private def nextWrites (mode failAt : Nat) (outcome : WriteOutcome) (calls : List (List Nat)) :
    Nat × List (List Nat) :=
  let (code, attempted) := runWrites mode (failAt - outcome.calls.length) calls
  (code, outcome.calls ++ attempted)

private def step (bits : Nat) (config : WriteConfig) (input : List Nat)
    (mode failAt : Nat) (outcome : WriteOutcome) (item : Nat × Nat) : WriteOutcome := Id.run do
  if outcome.code != 0 then return outcome
  let (ch, i) := item
  let s := outcome.state
  let chunk := (input.drop outcome.count).take (i - outcome.count)
  if s.closer != 0 then
    if ch != s.closer then return outcome
    let close := if ch = 255 && config.stripEscape then chunk else chunk ++ [ch]
    return { outcome with count := i + 1, state := closeEscape bits config (appendText bits s close) }
  if [9, 11, 10, 12].contains ch then
    let (closed, lineCells) := finishCell (countWidth bits (appendText bits s chunk)) (ch == 9)
    let consumed := { outcome with count := i + 1, state := closed }
    if ch != 10 && ch != 12 then return consumed
    let lined := { closed with lines := closed.lines ++ [[]] }
    if ch != 12 && lineCells != 1 then return { consumed with state := lined }
    let payload := (format config.formatting lined.buffer lined.lines 0 0 0 lined.lines.length).2
    let (status, calls) := nextWrites mode failAt consumed payload
    if status != 0 then return { consumed with state := lined, code := status, calls }
    let done := { consumed with state := initialWriteState, calls }
    if ch = 12 && config.formatting.output.debug then
      let (status, calls) := nextWrites mode failAt done [[45, 45, 45, 10]]
      return { done with code := status, calls }
    return done
  if ch == 255 || (config.filterHTML && (ch == 60 || ch == 38)) then
    let pending := countWidth bits (appendText bits s chunk)
    let closer := (startEscape 0 (UInt8.ofNat ch)).toNat
    let n := if ch == 255 && config.stripEscape then i + 1 else i
    return { outcome with count := n, state := { pending with closer } }
  return outcome

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:523–594.
Models valid buffered state and destination returns, tracking attempted writes. -/
def writerWrite (bits : Nat) (config : WriteConfig) (state : WriteState)
    (input : List Nat) (mode failAt : Nat) : WriteOutcome :=
  let done := input.zipIdx.foldl (step bits config input mode failAt) ⟨0, 0, state, []⟩
  if done.code = 0 then
    { done with count := input.length, state := appendText bits done.state (input.drop done.count) }
  else done

theorem writerWrite_empty (bits : Nat) (config : WriteConfig) (state : WriteState) (mode failAt : Nat) :
    (writerWrite bits config state [] mode failAt).count = 0 ∧
    (writerWrite bits config state [] mode failAt).calls = [] := by
  constructor <;> rfl

end GoLean.Text.Tabwriter

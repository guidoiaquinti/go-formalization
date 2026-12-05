namespace GoLean.Cmd.Link.Internal.Ld.OutBufLifecycle

inductive Handle where
  | none
  | writable
  | readOnly
  | closed

structure State where
  handle : Handle
  name : Nat
  offset : Int
  heap : List Nat
  disk : List Nat
  isView : Bool

def handlePresent : Handle → Bool
  | .none => false
  | _ => true

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:75–87. Error codes
distinguish an existing handle and a failed path open. -/
def openFile (state : State) (pathAvailable : Bool) : Nat × State :=
  if handlePresent state.handle then (1, state)
  else if !pathAvailable then (2, state)
  else (0, {state with handle := .writable, name := 2, offset := 0, disk := []})

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:108–131. Flush heap
storage before closing. A failed write or close preserves the handle.
The represented file position is zero and the buffer is not mapped. -/
def close (state : State) : Nat × State :=
  if state.isView then (3, state) else
  match state.handle with
  | .none => (0, state)
  | .readOnly => if state.heap.isEmpty then (0, {state with handle := .none}) else (4, state)
  | .closed => (4, state)
  | .writable =>
    (0, {state with handle := .none, disk := state.heap ++ state.disk.drop state.heap.length})

/-- Go 1.27.0 src/cmd/link/internal/ld/outbuf.go:135–145. Close without
flushing and discard handle errors. Closing a view panics. -/
def errorClose (state : State) : Nat × State :=
  if state.isView then (5, state) else (0, {state with handle := .none})

theorem openFile_openHandle (state : State) (h : handlePresent state.handle = true) :
    openFile state true = (1, state) := by simp [openFile, h]
theorem close_view (state : State) (h : state.isView = true) :
    close state = (3, state) := by simp [close, h]
theorem errorClose_view (state : State) (h : state.isView = true) :
    errorClose state = (5, state) := by simp [errorClose, h]

end GoLean.Cmd.Link.Internal.Ld.OutBufLifecycle

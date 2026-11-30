namespace GoLean.Compress.Flate.ReaderLifecycle

def windowSize : Nat := 32768

def probes : List Nat := [0, 1, 17, 1023, 32767]

structure Dictionary where
  cursor : Nat := 0
  full : Bool := false
  cells : List Nat := List.replicate 5 0

structure Preset where
  length : Nat
  salt : Nat

/-- The native preset bytes, projected to the five observed window locations. -/
def initializeDictionary (old : Dictionary) (preset : Preset) : Dictionary :=
  let used := min preset.length windowSize
  let sourceOffset := preset.length-used
  let full := used == windowSize
  let cells := (probes.zip old.cells).map fun (index,previous) =>
    if index < used then ((sourceOffset+index)*29+preset.salt) % 256 else previous
  ⟨if full then 0 else used, full,cells⟩

structure Transient where
  offset : Nat := 0
  bitWord : Nat := 0
  bitWidth : Nat := 0
  stepState : Nat := 0
  final : Bool := false
  error : Nat := 0
  output : List Nat := []
  temp : List Nat := [0,0,0,0]
  huffman : List Nat := [0,0,0,0]
  copy : List Nat := [0,0]

structure State where
  source : Nat := 0
  buffer : Nat := 0
  allocations : Nat := 0
  buffered : Nat := 0
  initialStep : Bool := false
  bitStorage : List Nat := [0,0]
  window : Dictionary := {}
  transient : Transient := {}

/-- Source indices distinguish a Reader passthrough, a read-only
source wrapped in bufio, and a nil source passed to bufio. -/
def makeReader (s : State) (source : Nat) : State :=
  if source == 0 then { s with source, buffer := 0, buffered := 0 }
  else if s.buffer != 0 then { s with source, buffered := 0 }
  else
    let next := s.allocations+1
    { s with source, buffer := next, allocations := next, buffered := 0 }

def newReader (source : Nat) : State :=
  makeReader { initialStep := true } source

def newReaderDict (source : Nat) (preset : Preset) : State :=
  { newReader source with window := initializeDictionary {} preset }

/-- Go 1.27.0 compress/flate/inflate.go:786.
Retains the owned buffer, code scratch and dictionary allocation. -/
def reset (s : State) (source : Nat) (preset : Preset) : State :=
  let reader := makeReader { s with initialStep := true, transient := {} } source
  { reader with window := initializeDictionary reader.window preset }

def close (s : State) : Nat :=
  if s.transient.error == 1 then 0 else s.transient.error

theorem makeReader_direct (s : State) : (makeReader s 0).buffer = 0 := rfl

theorem newReader_ready (source : Nat) : (newReader source).initialStep = true := by
  simp only [newReader, makeReader]
  split
  · rfl
  · split <;> rfl

theorem newReaderDict_empty (source salt : Nat) :
    (newReaderDict source ⟨0,salt⟩).window.cursor = 0 := rfl

theorem reset_clears (s : State) (source : Nat) (preset : Preset) :
    (reset s source preset).transient.offset = 0 := by
  simp only [reset,makeReader]
  split
  · rfl
  · split <;> rfl

theorem close_eof (s : State) (condition : s.transient.error = 1) : close s = 0 := by
  simp [close,condition]

end GoLean.Compress.Flate.ReaderLifecycle

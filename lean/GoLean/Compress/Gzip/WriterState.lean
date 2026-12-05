namespace GoLean.Compress.Gzip

structure HeaderState where
  comment : String := ""
  extra : Option (List Nat) := none
  modTime : Int := 0
  name : String := ""
  os : Nat := 255

structure WriterState where
  header : HeaderState
  sink : Nat
  level : Int
  compressor : Option Nat
  wroteHeader : Bool := false
  closed : Bool := false
  buffer : List Nat := List.replicate 10 0
  digest : Nat := 0
  size : Nat := 0
  failed : Bool := false

/-- Go 1.27.0 compress/gzip/gzip.go:77–90. An existing compressor
is retained, with its reset destination represented by the sink token. -/
def writerInit (state : WriterState) (sink : Nat) (level : Int) : WriterState :=
  {header := {}, sink, level, compressor := state.compressor.map (fun _ => sink)}

def newWriterLevel (sink : Nat) (level : Int) : Except Int WriterState :=
  if level < -2 || level > 9 then .error level
  else .ok (writerInit {header := {}, sink, level, compressor := none} sink level)

def newWriter (sink : Nat) : Except Int WriterState :=
  newWriterLevel sink (-1)

def writerReset (state : WriterState) (sink : Nat) : WriterState :=
  writerInit state sink state.level

theorem writerInit_fields (state : WriterState) (sink : Nat) (level : Int) :
    (writerInit state sink level).header.os = 255 ∧
    (writerInit state sink level).compressor = state.compressor.map (fun _ => sink) ∧
    (writerInit state sink level).wroteHeader = false := ⟨rfl,rfl,rfl⟩

theorem newWriterLevel_invalid (sink : Nat) (level : Int)
    (invalid : level < -2 ∨ level > 9) :
    newWriterLevel sink level = .error level := by
  simp [newWriterLevel, invalid]

theorem newWriter_default (sink : Nat) :
    newWriter sink = .ok {header := {}, sink, level := -1, compressor := none} := rfl

theorem writerReset_fields (state : WriterState) (sink : Nat) :
    (writerReset state sink).level = state.level ∧
    (writerReset state sink).sink = sink ∧
    (writerReset state sink).closed = false := ⟨rfl,rfl,rfl⟩

end GoLean.Compress.Gzip

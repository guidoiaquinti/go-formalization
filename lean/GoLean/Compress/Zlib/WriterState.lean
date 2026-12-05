namespace GoLean.Compress.Zlib

structure WriterState where
  sink : Nat
  level : Int
  dictionary : Option (List Nat)
  compressor : Option Nat
  digest : Option Nat
  failed : Bool
  scratch : List Nat
  wroteHeader : Bool

/-- Go 1.27.0 compress/zlib/writer.go:76–85. The compressor and
checksum are initialized lazily by the first write operation. -/
def newWriterLevelDict (sink : Nat) (level : Int) (dict : Option (List Nat)) :
    Except Int WriterState :=
  if level < -2 || level > 9 then .error level
  else .ok ⟨sink,level,dict,none,none,false,[0,0,0,0],false⟩

def newWriterLevel (sink : Nat) (level : Int) : Except Int WriterState :=
  newWriterLevelDict sink level none

def newWriter (sink : Nat) : Except Int WriterState :=
  newWriterLevelDict sink (-1) none

/-- Go 1.27.0 compress/zlib/writer.go:90–102. Compressor state is
projected as the sink of an existing compressor after its reset call. -/
def reset (state : WriterState) (sink : Nat) : WriterState :=
  ⟨sink,state.level,state.dictionary,state.compressor.map (fun _ => sink),
    state.digest.map (fun _ => 1),false,[0,0,0,0],false⟩

theorem newWriterLevelDict_invalid (sink : Nat) (level : Int) (dict : Option (List Nat))
    (invalid : level < -2 ∨ level > 9) :
    newWriterLevelDict sink level dict = .error level := by
  simp [newWriterLevelDict, invalid]

theorem newWriterLevel_valid (sink : Nat) (level : Int) (lower : -2 ≤ level)
    (upper : level ≤ 9) :
    newWriterLevel sink level = .ok ⟨sink,level,none,none,none,false,[0,0,0,0],false⟩ := by
  simp [newWriterLevel,newWriterLevelDict, Int.not_lt.mpr lower, Int.not_lt.mpr upper]

theorem newWriter_default (sink : Nat) :
    newWriter sink = .ok ⟨sink,-1,none,none,none,false,[0,0,0,0],false⟩ := rfl

theorem reset_fields (state : WriterState) (sink : Nat) :
    (reset state sink).level = state.level ∧ (reset state sink).dictionary = state.dictionary ∧
    (reset state sink).sink = sink ∧ (reset state sink).wroteHeader = false :=
  ⟨rfl,rfl,rfl,rfl⟩

end GoLean.Compress.Zlib

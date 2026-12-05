namespace GoLean.Internal.Coverage.SliceWriter

structure WriteSeeker where
  bytes : List Nat
  offset : BitVec 64

def bytesWritten (state : WriteSeeker) : List Nat := state.bytes

/-- Go 1.27.0 internal/coverage/slicewriter/slicewriter.go:22–33. -/
def write (state : WriteSeeker) (source : List Nat) : WriteSeeker × Nat :=
  let offset := state.offset.toNat
  let bytes := state.bytes.take offset ++ source ++ state.bytes.drop (offset+source.length)
  (⟨bytes,state.offset + BitVec.ofNat 64 source.length⟩,source.length)

/-- Go 1.27.0 internal/coverage/slicewriter/slicewriter.go:38–62.
An error result records its category and the attempted signed offset. -/
def seek (state : WriteSeeker) (offset : BitVec 64) (whence : Int) :
    WriteSeeker × Int × Nat × Int :=
  let next := if whence == 0 then offset
    else if whence == 1 then state.offset + offset
    else BitVec.ofNat 64 state.bytes.length + offset
  if whence < 0 || whence > 2 then (state,0,2,whence)
  else if next != state.offset && (next.toInt < 0 || next.toInt > Int.ofNat state.bytes.length) then
    (state,0,1,next.toInt)
  else ({state with offset := next},next.toInt,0,0)

/-- Go 1.27.0 internal/coverage/slicewriter/slicewriter.go:71–81.
The method returns nil error even when it copies no bytes. -/
def read (state : WriteSeeker) (destination : List Nat) :
    WriteSeeker × List Nat × Nat :=
  let result := (state.bytes.drop state.offset.toNat).take destination.length
  ({state with offset := state.offset + BitVec.ofNat 64 result.length},
    result ++ destination.drop result.length,result.length)

theorem bytesWritten_value (state : WriteSeeker) : bytesWritten state = state.bytes := rfl
theorem write_count (state : WriteSeeker) (source : List Nat) :
    (write state source).2 = source.length := rfl

theorem seek_unsupported (state : WriteSeeker) (offset : BitVec 64) (whence : Int)
    (invalid : whence < 0 ∨ whence > 2) :
    seek state offset whence = (state,0,2,whence) := by
  simp [seek, invalid]

theorem read_empty (state : WriteSeeker) : (read state []).2 = ([],0) := by
  simp [read]

end GoLean.Internal.Coverage.SliceWriter

import GoLean.Internal.Coverage.StringTable
import GoLean.Internal.Coverage.SliceReader

namespace GoLean.Internal.Coverage.StringTable

structure WriteResult where
  scratch : List Nat
  calls : List (List Nat)
  error : Nat

abbrev Sink := Nat → List Nat → Nat × Bool

private def send (sink : Sink) (state : WriteResult) (data : List Nat) (isLength : Bool) :
    WriteResult :=
  let (count,failed) := sink state.calls.length data
  ⟨if isLength then data else state.scratch,state.calls ++ [data],
    if failed then 1 else if count != data.length then (if isLength then 2 else 3) else 0⟩

private def writeEntries (sink : Sink) (state : WriteResult) : List (List Nat) → WriteResult
  | [] => state
  | entry :: rest =>
    let state := send sink state (Uleb128.appendUleb128 [] entry.length) true
    if state.error != 0 then state
    else
      let state := send sink state entry false
      if state.error != 0 then state else writeEntries sink state rest

/-- Go 1.27.0 internal/coverage/stringtab/stringtab.go:70–95. -/
def write (w : Writer) (sink : Sink) : WriteResult :=
  let state := send sink ⟨w.scratch,[],0⟩ (Uleb128.appendUleb128 [] w.entries.length) true
  if state.error != 0 then state else writeEntries sink state w.entries

structure Reader where
  source : SliceReader.Reader
  strings : List (List Nat)

def newReader (source : SliceReader.Reader) : Reader := ⟨source,[]⟩

def entries (r : Reader) : Nat := r.strings.length

def get (r : Reader) (index : Nat) : Option (List Nat) := r.strings[index]?

private def readEntries : Nat → Reader → Reader × Bool
  | 0, state => (state,false)
  | fuel+1, state =>
    let (source,length) := SliceReader.readULEB128 state.source
    let state := {state with source := source}
    match length with
    | none => (state,true)
    | some length =>
      let (source,text) := SliceReader.readString source (BitVec.ofNat 64 length).toInt
      let state := {state with source := source}
      match text with
      | none => (state,true)
      | some (bytes, _) => readEntries fuel {state with strings := state.strings ++ [bytes]}

/-- Go 1.27.0 internal/coverage/stringtab/stringtab.go:122–129.
The count is bounded to allocations representable as a nonnegative Go int. -/
def read (r : Reader) : Reader × Bool :=
  let (source,count) := SliceReader.readULEB128 r.source
  match count with
  | none => ({r with source := source},true)
  | some count =>
    if (BitVec.ofNat 64 count).toInt < 0 then ({r with source := source},true)
    else readEntries count ⟨source,[]⟩

theorem write_first_error (w : Writer) (sink : Sink)
    (failed : (sink 0 (Uleb128.appendUleb128 [] w.entries.length)).2 = true) :
    (write w sink).error = 1 := by
  simp [write, send, failed]

theorem newReader_empty (source : SliceReader.Reader) :
    newReader source = ⟨source,[]⟩ := rfl
theorem entries_value (r : Reader) : entries r = r.strings.length := rfl
theorem get_empty (source : SliceReader.Reader) (index : Nat) :
    get (newReader source) index = none := by simp [get, newReader]
theorem read_empty : (read (newReader (SliceReader.newReader [] false))).2 = true := rfl

end GoLean.Internal.Coverage.StringTable

import GoLean.Internal.Coverage.SliceWriter
import GoLean.Internal.Coverage.Uleb128

namespace GoLean.Internal.Coverage.EncodeCounter

structure Writer where
  flavor : Nat
  scratch : List Nat
  strings : List (List Nat)
  segments : BitVec 32

def newWriter (flavor : Nat) : Writer := ⟨flavor, List.replicate 64 0, [[]], 0⟩

private def littleEndian (width value : Nat) : List Nat :=
  (List.range width).map (fun i => (value >>> (8 * i)) % 256)

private def magic : List Nat := [0, 99, 119, 109]

def writeHeader (flavor : Nat) (hash : List Nat) : List Nat :=
  magic ++ littleEndian 4 1 ++ hash ++ [flavor, 0] ++ List.replicate 6 0

def writeFooter (segments : BitVec 32) : BitVec 32 × List Nat :=
  let next := segments + 1
  (next, magic ++ List.replicate 4 0 ++ littleEndian 4 next.toNat ++ List.replicate 4 0)

def padToFourByteBoundary (state : SliceWriter.WriteSeeker) : SliceWriter.WriteSeeker :=
  let remaining := state.bytes.length % 4
  if remaining = 0 then state
  else (SliceWriter.write state (List.replicate (4 - remaining) 0)).1

def patchSegmentHeader (state : SliceWriter.WriteSeeker) (entries strings args : Nat) :
    SliceWriter.WriteSeeker :=
  let header := littleEndian 8 entries ++ littleEndian 4 strings ++ littleEndian 4 args
  { (SliceWriter.write { state with offset := 0 } header).1 with offset := state.offset }

structure FunctionCounters where
  packageID : Nat
  functionID : Nat
  counters : List Nat

def writeCounters (flavor : Nat) (entries : BitVec 64) (functions : List FunctionCounters)
    (visitorFailed : Bool) : BitVec 64 × List Nat × Bool :=
  let encode := if flavor = 1 then littleEndian 4 else Uleb128.appendUleb128 []
  let bytes := functions.flatMap fun f =>
    (f.counters.length :: f.packageID :: f.functionID :: f.counters).flatMap encode
  (entries + BitVec.ofNat 64 functions.length, bytes, visitorFailed)

theorem newWriter_empty (flavor : Nat) :
    (newWriter flavor).strings = [[]] ∧ (newWriter flavor).segments = 0 := ⟨rfl, rfl⟩

theorem writeHeader_size (flavor : Nat) (hash : List Nat) (size : hash.length = 16) :
    (writeHeader flavor hash).length = 32 := by simp [writeHeader, magic, littleEndian, size]

theorem writeFooter_count (segments : BitVec 32) :
    (writeFooter segments).1 = segments + 1 := rfl

theorem padToFourByteBoundary_aligned (state : SliceWriter.WriteSeeker)
    (aligned : state.bytes.length % 4 = 0) : padToFourByteBoundary state = state := by
  simp [padToFourByteBoundary, aligned]

theorem patchSegmentHeader_offset (state : SliceWriter.WriteSeeker) (entries strings args : Nat) :
    (patchSegmentHeader state entries strings args).offset = state.offset := rfl

theorem writeCounters_empty (flavor : Nat) (entries : BitVec 64) (failed : Bool) :
    writeCounters flavor entries [] failed = (entries, [], failed) := by
  simp [writeCounters]

end GoLean.Internal.Coverage.EncodeCounter

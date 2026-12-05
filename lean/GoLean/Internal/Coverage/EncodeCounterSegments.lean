import GoLean.Internal.Coverage.EncodeCounterParts
import GoLean.Internal.Coverage.StringTableWire

namespace GoLean.Internal.Coverage.EncodeCounter

abbrev Args := List (List Nat × List Nat)

def buildStringTable (args : Args) : StringTable.Writer :=
  let initial : StringTable.Writer := ⟨[[]], [([], 0)], true, false, []⟩
  args.foldl (fun w (key, value) =>
    (StringTable.lookup (StringTable.lookup w key).1 value).1) initial

structure SegmentHeader where
  entries : BitVec 64 := 0
  strings : Nat := 0
  args : Nat := 0

def writeSegmentPreamble (header : SegmentHeader) (args : Args) (table : StringTable.Writer) :
    SegmentHeader × List Nat :=
  let headerBytes := (patchSegmentHeader ⟨[], 0⟩ header.entries.toNat header.strings header.args).bytes
  let table := StringTable.freeze table
  let strings := (StringTable.write table (fun _ bytes => (bytes.length, false))).calls.flatten
  let sorted := args.mergeSort fun a b => decide (a.1 ≤ b.1)
  let positions := sorted.flatMap fun (key, value) =>
    [(StringTable.lookup table key).2.getD 0, (StringTable.lookup table value).2.getD 0]
  let argsBytes := (args.length :: positions).flatMap (Uleb128.appendUleb128 [])
  let raw := headerBytes ++ strings ++ argsBytes
  let padded := padToFourByteBoundary ⟨raw, BitVec.ofNat 64 raw.length⟩
  ({ header with strings := strings.length, args := padded.bytes.length - 16 - strings.length },
    padded.bytes)

structure SegmentResult where
  header : SegmentHeader
  segments : BitVec 32
  bytes : List Nat
  failed : Bool

/-- Raw segment output for a successful sink. A visitor error discards the
staged bytes but retains the updated header count. -/
def appendSegment (flavor : Nat) (state : SegmentResult) (args : Args)
    (functions : List FunctionCounters) (visitorFailed : Bool) : SegmentResult :=
  let (header, preamble) := writeSegmentPreamble state.header args (buildStringTable args)
  let (entries, body, failed) := writeCounters flavor header.entries functions visitorFailed
  let header := { header with entries := entries }
  if failed then { state with header := header, failed := true }
  else
    let patched := patchSegmentHeader ⟨preamble ++ body, 0⟩ entries.toNat header.strings header.args
    let (segments, footer) := writeFooter state.segments
    ⟨header, segments, state.bytes ++ patched.bytes ++ footer, false⟩

def write (flavor : Nat) (hash : List Nat) (args : Args) (functions : List FunctionCounters) :
    SegmentResult :=
  appendSegment flavor ⟨{}, 0, writeHeader flavor hash, false⟩ args functions false

theorem writeSegmentPreamble_preservesEntries (header : SegmentHeader) (args : Args)
    (table : StringTable.Writer) :
    (writeSegmentPreamble header args table).1.entries = header.entries := rfl

theorem appendSegment_error (flavor : Nat) (state : SegmentResult)
    (args : Args) (functions : List FunctionCounters) :
    (appendSegment flavor state args functions true).bytes = state.bytes := rfl

theorem write_success (flavor : Nat) (hash : List Nat) (args : Args)
    (functions : List FunctionCounters) : (write flavor hash args functions).failed = false := rfl

end GoLean.Internal.Coverage.EncodeCounter

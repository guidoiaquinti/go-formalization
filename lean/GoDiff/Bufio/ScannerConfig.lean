import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ScannerConfig

open GoLean.Bufio

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def renderSlice (s : ScanSlice) : String :=
  match s.storage with
  | none => "nil"
  | some storage => s!"{storage.length}:{bytes s.bytes}"

private def render (s : ScannerConfig) : String :=
  s!"{s.reader} {s.split} {s.maxTokenSize} {renderSlice s.token} {renderSlice s.buffer} {s.start} {s.finish} {s.error} {s.empties} {if s.scanCalled then 1 else 0} {if s.done then 1 else 0}"

private def makeSlice (capacity length : Int) : ScanSlice :=
  ⟨if capacity < 0 then none else some ((List.range capacity.toNat).map (fun n => (n + 250) % 256)), length.toNat⟩

def main : IO Unit := runTuple fun row => do
  let [reader, split, nextSplit, max, start, finish, sticky, empties, called, done, oldCapacity,
    newCapacity, newLength, tokenCapacity, tokenLength] := row
    | throw (IO.userError "expected scanner state and configuration fixture")
  let token := makeSlice tokenCapacity tokenLength
  let s : ScannerConfig := ⟨reader.toNat, split.toNat, 8192, token,
    makeSlice oldCapacity oldCapacity, start.toNat, finish.toNat, sticky.toNat, empties.toNat,
    called = 1, done = 1⟩
  let (bufferPanic, buffered) := scannerBuffer s (makeSlice newCapacity newLength) max
  let (splitPanic, splitState) := scannerSplit s nextSplit.toNat
  return String.intercalate " | " [render (newScanner reader.toNat),
    s!"{if bufferPanic then 1 else 0} {render buffered}", s!"{if splitPanic then 1 else 0} {render splitState}",
    renderSlice (scannerBytes s), bytes (scannerText s), toString (scannerErr s)]

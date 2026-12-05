import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ScannerLoop

open GoLean.Bufio

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def showSlice (data : ScanSlice) : String :=
  match data.storage with
  | none => "nil"
  | some storage => s!"{storage.length}:{bytes data.bytes}"

private def flag (b : Bool) : Nat := if b then 1 else 0

def main : IO Unit := runTuple fun row => do
  let [capacity, start, finish, maximum, sticky, empties, called, done, length, chunk,
    idle, terminal, split, advance, newError, profile] := row
    | throw (IO.userError "expected scanner state and callback fixture")
  let pattern : Array Nat := #[65,10,66,13,10,67,255,68]
  let makeData := fun n : Nat => (List.range n).map fun i =>
    if profile = 0 then 65 else pattern[i % pattern.size]!
  let config : ScannerConfig := ⟨1, split.toNat, maximum, ⟨some [250], 1⟩,
    ⟨if capacity < 0 then none else some (makeData capacity.toNat), capacity.toNat⟩,
    start.toNat, finish.toNat, sticky.toNat, empties.toNat, called = 1, done = 1⟩
  let s : ScannerLoop := ⟨config, makeData length.toNat, chunk.toNat, idle.toNat, terminal.toNat, split.toNat, [], []⟩
  let (result, next) := scannerScan s
  let c := next.config
  let (advanced, afterAdvance) := scannerAdvance config advance
  let afterError := scannerSetErr config newError.toNat
  let splitCalls := next.splitCalls.map fun (eof, data) => s!"{flag eof}:{bytes data}"
  return s!"{result} {showSlice c.token} {showSlice c.buffer} {c.start} {c.finish} {c.error} {c.empties} {flag c.scanCalled} {flag c.done} {bytes next.readCalls} {String.intercalate "," splitCalls} | {flag advanced} {afterAdvance.start} {afterAdvance.error} | {afterError.error}"

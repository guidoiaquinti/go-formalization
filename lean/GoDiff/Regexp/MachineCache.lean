import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.MachineCache

open GoLean.Regexp

private def flag (value : Bool) : Nat := if value then 1 else 0
private def shape (s : CacheSlice) : String := s!"{s.length}:{s.capacity}"
private def queue (s : CacheQueue) : String := s!"{s.sparse}:{shape s.dense}"

private def render (s : CacheMachine) : String :=
  s!"{flag s.regexp} {flag s.prog} {shape s.captures} {String.intercalate "," (s.threadCaps.map shape)} {queue s.first} {queue s.second} {s.inputs.bytes} {s.inputs.reader} {s.inputs.text} {s.inputs.position} {flag s.inputs.atEnd}"

def main : IO Unit := runTuple fun row => do
  let [found, slot, instructions, wanted, length, capacity, threads, first, second, inputBytes, inputReader, inputText] := row
    | throw (IO.userError "expected regexp machine cache fixture")
  let shapeOf (n : Int) : CacheSlice := ⟨n.toNat, if n > 0 then n.toNat+1 else 0⟩
  let state : CacheMachine := ⟨true, true, ⟨length.toNat, capacity.toNat⟩,
    List.replicate threads.toNat ⟨1,2⟩,
    ⟨first.toNat, shapeOf first⟩, ⟨second.toNat, shapeOf second⟩,
    ⟨inputBytes, inputText.toNat, inputReader.toNat, 17, true⟩⟩
  let (reused, gotten) := regexpGet (if found = 1 then some state else none) slot.toNat instructions.toNat wanted.toNat
  let (deposited, afterPut) := regexpPut state slot.toNat
  return s!"{flag reused} {render gotten} | {deposited} {render afterPut}"

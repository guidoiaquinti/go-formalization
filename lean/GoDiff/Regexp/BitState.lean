import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.BitState

open GoLean.Regexp.BitState

private def flag (value : Bool) : Nat := if value then 1 else 0
private def shape (s : Shape) : String := s!"{s.length}:{s.capacity}"
private def render (s : VisitState) : String :=
  let words := String.intercalate "," (s.visited.map toString)
  let jobs := String.intercalate "," (s.jobs.map fun j => s!"{j.pc}:{j.position}:{flag j.continuation}")
  s!"[{words}] [{jobs}]"

def main : IO Unit := runTuple fun row => do
  let [pooled, inst, finish, ncap, jobs, visited, cap, matchCap, pc, position, failed, continuation, word, oldBytes, oldReader, oldText] := row
    | throw (IO.userError "expected regexp backtracking fixture")
  let (hit, marker) := newBitState (if pooled = 1 then some 17 else none)
  let cleared := freeBitState ⟨oldBytes, oldText.toNat, oldReader.toNat, 7, true⟩
  let initial : ResetState := ⟨⟨jobs.toNat, jobs.toNat⟩, ⟨visited.toNat, visited.toNat⟩,
    ⟨cap.toNat, cap.toNat⟩, ⟨matchCap.toNat, matchCap.toNat⟩⟩
  let (endPos, resetState) := reset initial inst.toNat finish.toNat ncap.toNat
  let s : VisitState := ⟨finish.toNat, [word.toNat, word.toNat, word.toNat, word.toNat], []⟩
  let (fresh, afterVisit) := shouldVisit s pc.toNat position.toNat
  let (again, _) := shouldVisit afterVisit pc.toNat position.toNat
  let afterPush := push s pc.toNat position.toNat (failed = 1) (continuation = 1)
  let maxLen := ((maxBitStateLen inst.toNat).map toString).getD "panic"
  return String.intercalate " | " [s!"{flag hit} {marker}", s!"{cleared.bytes} {cleared.reader} {cleared.text} {cleared.position} {flag cleared.atEnd}",
    maxLen, toString (flag (shouldBacktrack inst.toNat)),
    s!"{endPos} {shape resetState.jobs} {shape resetState.visited} {shape resetState.captures} {shape resetState.matchCaptures}",
    s!"{flag fresh} {flag again} {render afterVisit}", render afterPush]

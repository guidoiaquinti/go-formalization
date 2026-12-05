import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.StackFrames

open GoLean.Internal.Trace.Traceviewer

private def parse (xs : List Int) : List StackInputFrame :=
  match xs with
  | pc :: label :: line :: rest =>
    ⟨pc.toNat.toUInt64, "fn" ++ toString label, line⟩ :: parse rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let next :: firstCount :: secondCount :: tail := row | throw (IO.userError "expected stack profile")
  let left := (tail.take (firstCount.toNat * 3))
  let right := ((tail.drop left.length).take (secondCount.toNat * 3))
  let third := tail.drop (left.length + right.length)
  let (s1, id1, emitted1) := stack ⟨next, []⟩ (parse left)
  let (s2, id2, emitted2) := buildBranch s1 0 (parse right)
  let (s3, id3, emitted3) := stack s2 (parse third)
  let frames := emitted1 ++ emitted2 ++ emitted3
  let lookup := fun (key : String) =>
    if key = "-1" then some (-2)
    else (frames.find? (fun f => toString f.id == key)).map StackFrameRecord.parent
  let renderWalk := fun id => String.intercalate "," ((walkStackFrames lookup (frames.length + 2) id).map toString)
  let out := String.intercalate ";" (frames.map fun f => s!"{f.id}:{f.parent}:{f.name}")
  return s!"{id1} {id2} {id3} {s3.next}|{out}|{renderWalk id1};{renderWalk id2};{renderWalk id3};{renderWalk (-1)};{renderWalk 0}"

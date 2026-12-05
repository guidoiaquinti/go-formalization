import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.InputReader

open GoLean.Regexp.InputReader

private def flag (value : Bool) : Nat := if value then 1 else 0
private def observe (s : Option State) (key : Option (List Nat)) (p : Int) : String :=
  s!"{flag (canCheckPrefix s)} {flag (hasPrefix s key)} {index s key p} {context s p}"

def main : IO Unit := runTuple fun row => do
  let [initial, atEnd, p1, p2, p3, r1, w1, e1, r2, w2, e2, r3, w3, e3, useNil, nilKey] := row
    | throw (IO.userError "expected reader and three rune replies")
  let s : State := ⟨initial, atEnd = 1, [⟨r1,w1,e1 ≠ 0⟩, ⟨r2,w2,e2 ≠ 0⟩, ⟨r3,w3,e3 ≠ 0⟩], 0⟩
  let key := if nilKey = 1 then none else some [65, 66]
  let (rows, _) := [p1,p2,p3].foldl (fun (rows, previous) position =>
    let ((r, w), next) := step previous position
    (rows ++ [s!"{r} {w} {next.position} {flag next.atEnd} {next.calls}"], next)) ([], s)
  let access := observe (if useNil = 1 then none else some s) key p1
  return access ++ " | " ++ String.intercalate " | " rows

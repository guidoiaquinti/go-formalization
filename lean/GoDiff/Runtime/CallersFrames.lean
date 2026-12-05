import GoLean.Runtime.CallersFrames

open GoLean.Runtime.CallersFrames

def trace (fuel : Nat) (cursor : Cursor) : List String :=
  match fuel with
  | 0 => []
  | n + 1 =>
    let (frame, more, rest) := next cursor
    s!"{frame.getD "-"}:{more}" :: trace n rest

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    let raw := row.trimAsciiEnd.toString.toList
    let pcs := raw.map (fun ch => if ch == 'x' then none else some (String.singleton ch))
    output.putStrLn (String.intercalate "," (trace (pcs.length + 2) (callersFrames pcs)))

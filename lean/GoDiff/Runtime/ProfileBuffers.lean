import GoLean.Runtime.ProfileBuffers

open GoLean.Runtime.ProfileBuffers

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | [kind, records, size] =>
      let profile := if kind == "thread" then threadCreateProfile else blockProfile
      let (n, ok, written) := profile records.toNat! size.toNat!
      output.putStrLn s!"{n} {ok} {written}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")

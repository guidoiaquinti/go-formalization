import GoLean.Runtime.StackThread

open GoLean.Runtime.StackThread

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | "s" :: capacity :: bytes =>
      let (count, written) := stack capacity.toNat! (bytes.map String.toNat!)
      output.putStrLn (String.intercalate " " (toString count :: written.map toString))
    | [op, depth] =>
      let (n, linked) := if op == "L" then lock depth.toNat! else unlock depth.toNat!
      output.putStrLn s!"{n} {linked}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")

import GoLean.Runtime.NanosecondsFormat

open GoLean.Runtime.NanosecondsFormat

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | [size, ns] =>
      let (offset, value) := fmtNSAsMS size.toNat! ns.toNat!
      output.putStrLn s!"{offset}:{value}"
    | _ => throw (IO.userError s!"bad nanoseconds formatter row {row}")

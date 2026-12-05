import GoLean.Runtime.MemProfileStack

open GoLean.Runtime.MemProfileStack

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | allocB :: freeB :: allocO :: freeO :: raw =>
      let record := Record.mk allocB.toInt! freeB.toInt! allocO.toInt! freeO.toInt!
        (raw.map String.toNat!)
      output.putStrLn (String.intercalate " " (stack record |>.map toString))
    | _ => throw (IO.userError s!"bad memory profile row {row}")

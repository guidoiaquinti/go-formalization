import GoLean.Runtime.StackRecord

open GoLean.Runtime.StackRecord

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    let slots := (row.trimAsciiEnd.toString.splitOn " ").map String.toNat!
    output.putStrLn (String.intercalate " " (stack slots |>.map toString))

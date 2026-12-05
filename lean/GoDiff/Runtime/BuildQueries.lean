import GoLean.Runtime.BuildQueries

open GoLean.Runtime.BuildQueries

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | [startup, root, build] =>
      output.putStrLn s!"{goroot startup root}|{version build}|{numCgoCall 0 []}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")

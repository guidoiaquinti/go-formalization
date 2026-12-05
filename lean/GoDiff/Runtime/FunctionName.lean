import GoLean.Runtime.FunctionName

open GoLean.Runtime.FunctionName

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    output.putStrLn (funcNameForPrint (row.dropEnd 1).toString)

import GoLean.Runtime.PrintFunctionName

open GoLean.Runtime.PrintFunctionName

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    output.putStrLn (printFuncName (row.dropEnd 1).toString)

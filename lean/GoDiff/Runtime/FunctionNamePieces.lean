import GoLean.Runtime.FunctionNamePieces

open GoLean.Runtime.FunctionNamePieces

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    let p := funcNamePiecesForPrint (row.dropEnd 1).toString
    output.putStrLn (String.intercalate "|" [p.first, p.second, p.third, p.fourth, p.fifth])

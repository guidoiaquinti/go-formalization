import GoLean.Cmp.Or

open GoLean.Cmp

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let parts := (line.trimAscii.toString.splitOn " ").filter (· != "")
    let some values := parts.mapM String.toNat? | throw (IO.userError s!"invalid cmp.Or row: {line}")
    stdout.putStrLn (toString (orFirst 0 (· == 0) values))

import GoLean.Internal.Trace.Traceviewer.GoCmd

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let [platform, state, root] := (row.dropEnd 1).toString.splitOn "\t"
      | throw (IO.userError "expected platform, stat outcome, and root")
    stdout.putStrLn (goCmd (platform == "windows") root (state == "present"))

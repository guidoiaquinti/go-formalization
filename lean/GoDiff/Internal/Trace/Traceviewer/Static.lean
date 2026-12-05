import GoLean.Internal.Trace.Traceviewer.Static

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let response := match staticHandler (row.dropEnd 1).toString with
      | .traceViewer => "trace"
      | .webComponents => "components"
      | .missing => "missing"
    stdout.putStrLn response

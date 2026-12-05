import GoLean.Internal.Trace.Traceviewer.MMUHandler

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let route := match mmuHandler (row.dropEnd 1).toString with
      | .plot => "plot"
      | .details => "details"
      | .page => "page"
    stdout.putStrLn route

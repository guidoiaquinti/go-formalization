import GoLean.Runtime.EnvReparse

open GoLean.Runtime.EnvReparse

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | ["reparse", env, defaults, labels, trace] =>
      output.putStrLn s!"{reparsedebugvars env defaults "tracebacklabels" labels.toInt!} {reparsedebugvars env defaults "traceallocfree" trace.toInt!}"
    | "env" :: entries =>
      output.putStrLn (String.intercalate "|" (environ entries))
    | _ => throw (IO.userError s!"bad fixture row: {row}")

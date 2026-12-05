import GoLean.Runtime.DebugParsers

open GoLean.Runtime.DebugParsers

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.dropEnd 1).toString.splitOn "|" with
    | ["bytes", text] =>
      let parsed := parseByteCount text
      output.putStrLn s!"{parsed.getD 0} {parsed.isSome}"
    | ["debug", text, initial, incremental, preSeen] =>
      let (value, seen) := parsegodebug text "tracebacklabels" initial.toInt!
        (incremental == "true") (preSeen == "true")
      let (_, unknown) := parsegodebug text "golean_telemetry" 0 (incremental == "true") false
      output.putStrLn s!"{value} {seen} {unknown}"
    | ["boot", text] =>
      let (labels, depth) := parseRuntimeDebugVars text
      output.putStrLn s!"{labels} {depth}"
    | _ => throw (IO.userError s!"bad fixture row: {row}")

import GoLean.Runtime.GoroutineControl

open GoLean.Runtime.GoroutineControl

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | [action, depthText, slotsText, yieldsText] =>
      let depth := depthText.toNat!
      let slots := slotsText.toNat!
      let yields := yieldsText.toNat!
      let before := (List.range (depth + 1)).reverse.map fun frame => s!"enter:{frame}"
      let defers := (List.range (depth + 1)).map fun frame =>
        (List.range slots).map fun slot => s!"defer:{frame}:{slot}"
      let normal := (List.range (depth + 1)).flatMap fun frame =>
        s!"leave:{frame}" :: ((defers[frame]?.getD []).reverse.map (· ++ ":nil"))
      let resumed := (List.range yields).flatMap fun call => [s!"yield:{call}", s!"resume:{call}"]
      let trace :=
        if action == "exit" then
          goexit (before ++ ["exit"]) defers normal
        else
          gosched before (resumed ++ normal)
      output.putStrLn (String.intercalate "," trace)
    | _ => throw (IO.userError s!"bad fixture row: {row}")

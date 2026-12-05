import GoLean.Go.Doc.Comment.ListSpacing

open GoLean.Go.Doc.Comment

private def parseCount (token : String) : IO (Option Nat) :=
  if token == "nil" then pure none
  else
    match token.toNat? with
    | some count => pure (some count)
    | none => throw (IO.userError s!"invalid count: {token}")

private def render : Option Bool → String
  | none => "panic"
  | some result => toString result

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let tokens := (line.trimAscii.toString.splitOn " ")
    match tokens with
    | ["nil"] => stdout.putStrLn (render (listBlankBefore false false none) ++
          " " ++ render (listBlankBetween false none))
    | before :: between :: counts => do
      let items ← counts.mapM parseCount
      let before := before == "1"
      let between := between == "1"
      stdout.putStrLn (render (listBlankBefore before between (some items)) ++
        " " ++ render (listBlankBetween between (some items)))
    | _ => throw (IO.userError s!"invalid row: {line}")

import GoLean.Go.Doc.Comment.OldHeading

open GoLean.Go.Doc.Comment

private def parseInt (s : String) : IO Int :=
  match s.toInt? with
  | some n => pure n
  | none => throw (IO.userError s!"not an integer: {s}")

private def parseBytes (text : String) : IO (List (BitVec 8)) :=
  (text.splitOn ",").tail.mapM fun field => do pure (BitVec.ofInt 8 (← parseInt field))

private def showBytes (data : List (BitVec 8)) : String :=
  "x" ++ String.join (data.map fun b => "," ++ toString b.toNat)

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let width :: offset :: line :: all := row.trimAscii.toString.splitOn " "
      | throw (IO.userError "invalid old heading row")
    let w := (← parseInt width).toNat
    let off := BitVec.ofInt w (← parseInt offset)
    let bytes ← parseBytes line
    let surrounding ← all.mapM parseBytes
    let recognized := (isOldHeading bytes surrounding off).map toString |>.getD "panic"
    let output ← match (oldHeading (some ()) bytes).text, (oldHeading (none : Option Unit) bytes).text with
      | .plain content .empty, .plain nilContent .empty =>
        pure (showBytes content ++ " " ++ showBytes nilContent)
      | _, _ => throw (IO.userError "unexpected heading node shape")
    stdout.putStrLn (recognized ++ " " ++ output)

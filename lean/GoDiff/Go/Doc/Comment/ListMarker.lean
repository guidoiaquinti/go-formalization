import GoLean.Go.Doc.Comment.ListMarker

open GoLean.Go.Doc.Comment

private def showBytes (data : List (BitVec 8)) : String :=
  "x" ++ String.join (data.map fun b => "," ++ toString b.toNat)

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let fields := (row.trimAscii.toString.splitOn ",").tail
    let bytes ← fields.mapM fun v =>
      match v.toNat? with
      | some b => pure (BitVec.ofNat 8 b)
      | none => throw (IO.userError s!"not a byte: {v}")
    let (num, rest, ok) := match listMarker bytes with
      | none => ([], [], false)
      | some (num, rest) => (num, rest, true)
    stdout.putStrLn s!"{showBytes num} {showBytes rest} {ok} {isList bytes}"

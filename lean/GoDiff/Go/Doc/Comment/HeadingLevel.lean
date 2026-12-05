import GoLean.Go.Doc.Comment.HeadingLevel

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let some level := line.trimAscii.toString.toInt?
      | throw (IO.userError s!"invalid heading level: {line}")
    stdout.putStrLn (toString (GoLean.Go.Doc.Comment.headingLevel level))

import GoLean.Encoding.Xml.CharDataCopy

open GoLean.Encoding.Xml

def encode (data : Data) : String :=
  match data with
  | none => "nil"
  | some bytes => "some" ++ String.join (bytes.map (fun b => "," ++ toString b))

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let fields := row.trimAscii.toString.splitOn " "
    let a :: b :: x :: y :: kind :: bytes := fields
      | throw (IO.userError "expected two write indices, two byte values and a slice")
    let parse (field : String) : IO Nat :=
      match field.toNat? with
      | some value => pure value
      | none => throw (IO.userError s!"invalid number: {field}")
    let a ← parse a
    let b ← parse b
    let x ← parse x
    let y ← parse y
    let input ← if kind == "nil" then pure none else some <$> bytes.mapM parse
    let start := charDataCopy input
    let afterOriginal := writeOriginal start a x
    let afterCopy := writeCopy afterOriginal b y
    stdout.putStrLn (String.intercalate " " ([
      start.original, start.copied, afterOriginal.original, afterOriginal.copied,
      afterCopy.original, afterCopy.copied, (writeCopy start b y).original, (writeCopy start b y).copied].map encode))

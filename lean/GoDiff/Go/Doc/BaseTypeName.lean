import GoLean.Go.Doc.BaseTypeName

open GoLean.Go.Doc

private def parseExpr : List String → Option BaseTypeExpr
  | "i" :: name :: [] => some (.ident (name.drop 1).toString)
  | "q" :: name :: rest => (parseExpr rest).map (.selector · (name.drop 1).toString)
  | "x" :: rest => (parseExpr rest).map .index
  | "l" :: rest => (parseExpr rest).map .indexList
  | "p" :: rest => (parseExpr rest).map .paren
  | "s" :: rest => (parseExpr rest).map .star
  | ["o"] | ["a"] | ["f"] => some .other
  | _ => none

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let line ← stdin.getLine
    if line.isEmpty then break
    let some expr := parseExpr (line.trimAscii.toString.splitOn " ")
      | throw (IO.userError s!"invalid base-type expression: {line}")
    let (name, imported) := baseTypeName expr
    stdout.putStrLn s!"{if imported then 1 else 0} _{name}"

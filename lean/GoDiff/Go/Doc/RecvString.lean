import GoLean.Go.Doc.RecvString

open GoLean.Go.Doc

private def rawBytes (s : String) : IO (List Nat) :=
  if s.isEmpty then pure [] else (s.splitOn ",").mapM fun field =>
    match field.toNat? with
    | some b => if b < 256 then pure b else throw (IO.userError "invalid raw byte")
    | none => throw (IO.userError "missing raw byte")

private def param (token : String) : IO RecvParamExpr :=
  match token.splitOn "=" with
  | ["id", name] => return .ident (some (← rawBytes name))
  | ["nilid"] => return .ident none
  | ["other"] => return .other
  | _ => throw (IO.userError "invalid parameter")

private def expr (target : ReceiverExpr) (token : String) : IO ReceiverExpr :=
  match token.splitOn ":" with
  | ["id", name] => return .ident (some (← rawBytes name))
  | ["nilid"] => return .ident none
  | ["star"] => return .star (some target)
  | ["nilstar"] => return .star none
  | ["index", arg] => return .index target (← param arg)
  | "list" :: args => return .indexList target (← args.mapM param)
  | ["nilindex"] => return .nilIndex
  | ["nillist"] => return .nilIndexList
  | ["other"] | ["paren"] => return .other
  | _ => throw (IO.userError "invalid receiver expression")

def main : IO Unit := do
  let stdin ← IO.getStdin
  let stdout ← IO.getStdout
  repeat
    let row ← stdin.getLine
    if row.isEmpty then break
    let nodes := row.trimAscii.toString.splitOn " "
    let ast ← nodes.foldlM expr .other
    let result := match recvString ast with
      | none => "panic"
      | some name => "x" ++ String.intercalate "," (name.map toString)
    stdout.putStrLn result

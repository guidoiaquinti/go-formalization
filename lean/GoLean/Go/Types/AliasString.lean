namespace GoLean.Go.Types.AliasString

/-- A bound's identity controls grouping independently of its rendered text. -/
structure Parameter where
  name : String
  boundID : Nat
  boundText : String

private def writeParameters (prev : Parameter) : List Parameter → String
  | [] => " " ++ prev.boundText
  | next :: rest =>
    (if prev.boundID == next.boundID then "" else " " ++ prev.boundText) ++
      ", " ++ next.name ++ writeParameters next rest

/-- Go 1.27.0 src/go/types/alias.go:49 and typestring.go, TypeString and the
Alias case. Child renderings are supplied to the model. The default qualifier
uses the package import path, and the alias's RHS is not rendered. -/
def aliasString (path : Option String) (name : String) (args : List String)
    (params : List Parameter) : String :=
  let qualifier := path.map (fun p => if p.isEmpty then "" else p ++ ".") |>.getD ""
  let suffix := match args, params with
    | first :: rest, _ => "[" ++ String.intercalate ", " (first :: rest) ++ "]"
    | [], first :: rest => "[" ++ first.name ++ writeParameters first rest ++ "]"
    | [], [] => ""
  qualifier ++ name ++ suffix

theorem aliasString_unqualified (name : String) :
    aliasString none name [] [] = name := by
  simp [aliasString]

theorem aliasString_arguments (path name first : String) (rest : List String)
    (params : List Parameter) (nonempty : path ≠ "") :
    aliasString (some path) name (first :: rest) params =
      path ++ "." ++ name ++ ("[" ++ String.intercalate ", " (first :: rest) ++ "]") := by
  simp [aliasString, nonempty]

theorem aliasString_grouped (a b bound : String) (identity : Nat) :
    aliasString none "A" [] [⟨a, identity, bound⟩, ⟨b, identity, bound⟩] =
      "A" ++ ("[" ++ a ++ ", " ++ b ++ " " ++ bound ++ "]") := by
  simp [aliasString, writeParameters, String.append_assoc]

end GoLean.Go.Types.AliasString

namespace GoLean.Go.Doc.Comment

/-- The fields read by DocLink.DefaultURL, projected to raw string bytes. -/
structure LinkTarget where
  importPath : List UInt8
  receiver : List UInt8
  name : List UInt8

/-- Go 1.27.0, src/go/doc/comment/print.go:97–118.
The absent receiver models the nil pointer panic. -/
def defaultURL (link : Option LinkTarget) (base : List UInt8) : Option (List UInt8) :=
  match link with
  | none => none
  | some target =>
    if !target.importPath.isEmpty then
      let trailing := base.getLast? == some 47
      let basePrefix := if trailing then base else base ++ [47]
      let suffix := if trailing then [47] else []
      if target.name.isEmpty then
        some (basePrefix ++ target.importPath ++ suffix)
      else if !target.receiver.isEmpty then
        some (basePrefix ++ target.importPath ++ suffix ++ [35] ++ target.receiver ++ [46] ++ target.name)
      else
        some (basePrefix ++ target.importPath ++ suffix ++ [35] ++ target.name)
    else if !target.receiver.isEmpty then
      some ([35] ++ target.receiver ++ [46] ++ target.name)
    else
      some ([35] ++ target.name)

theorem defaultURL_nil (base : List UInt8) : defaultURL none base = none := rfl

theorem defaultURL_layout (target : LinkTarget) (base : List UInt8) :
    defaultURL (some target) base =
      let qualified := (if target.receiver.isEmpty then [] else target.receiver ++ [46]) ++ target.name
      let anchor := 35 :: qualified
      let packageTrail := if base.getLast? = some 47 then [47] else []
      let baseSeparator := if base.getLast? = some 47 then [] else [47]
      if target.importPath.isEmpty then some anchor
      else some (base ++ baseSeparator ++ target.importPath ++ packageTrail ++
        if target.name.isEmpty then [] else anchor) := by
  by_cases path : target.importPath.isEmpty
  all_goals by_cases name : target.name.isEmpty
  all_goals by_cases recv : target.receiver.isEmpty
  all_goals by_cases slash : base.getLast? = some 47
  all_goals simp [defaultURL, path, name, recv, slash, List.append_assoc]

end GoLean.Go.Doc.Comment

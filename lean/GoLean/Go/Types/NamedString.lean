namespace GoLean.Go.Types.NamedString

abbrev Bytes := List Nat
abbrev ParamGroup := List Bytes × Bytes

inductive Suffix where
  | plain
  | instantiated (arguments : List Bytes)
  | generic (groups : List ParamGroup)

structure Named where
  ownerPath : Bytes
  name : Bytes
  suffix : Suffix

private def qualify (path : Bytes) : Bytes :=
  if path.isEmpty then [] else path ++ [46]

private def brackets (fields : List Bytes) : Bytes :=
  [91] ++ List.intercalate [44, 32] fields ++ [93]

private def writeSuffix : Suffix → Bytes
  | .plain => []
  | .instantiated arguments => brackets arguments
  | .generic groups => brackets (groups.map fun (names, bound) =>
      List.intercalate [44, 32] names ++ [32] ++ bound)

/-- Go 1.27.0, go/types/named.go:619, with the default type qualifier.
The name is absent for a nil receiver or missing TypeName object. -/
def render : Option Named → Except Unit Bytes
  | none => .error ()
  | some t => .ok (qualify t.ownerPath ++ t.name ++ writeSuffix t.suffix)

theorem noObject : render none = .error () := rfl

theorem plainName (path name : Bytes) :
    render (some ⟨path, name, .plain⟩) =
      .ok (if path = [] then name else path ++ [46] ++ name) := by
  cases path <;> simp [render, qualify, writeSuffix]

theorem instanceArguments (path name : Bytes) (arguments : List Bytes) :
    render (some ⟨path, name, .instantiated arguments⟩) =
      .ok ((if path = [] then name else path ++ [46] ++ name) ++
        [91] ++ List.intercalate [44, 32] arguments ++ [93]) := by
  cases path <;> simp [render, qualify, writeSuffix, brackets, List.append_assoc]

theorem genericParameters (path name : Bytes) (groups : List ParamGroup) :
    render (some ⟨path, name, .generic groups⟩) =
      .ok ((if path = [] then name else path ++ [46] ++ name) ++ [91] ++
        List.intercalate [44, 32] (groups.map fun g =>
          List.intercalate [44, 32] g.1 ++ [32] ++ g.2) ++ [93]) := by
  cases path <;> simp [render, qualify, writeSuffix, brackets, List.append_assoc]

end GoLean.Go.Types.NamedString

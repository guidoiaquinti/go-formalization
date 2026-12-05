namespace GoLean.Go.Doc

/-- Nodes inspected by baseTypeName. Index arguments and source positions are
    omitted because the implementation never reads them. -/
inductive BaseTypeExpr where
  | ident (name : String)
  | index (base : BaseTypeExpr)
  | indexList (base : BaseTypeExpr)
  | selector (receiver : BaseTypeExpr) (name : String)
  | paren (base : BaseTypeExpr)
  | star (base : BaseTypeExpr)
  | other

/-- Go 1.27.0, src/go/doc/reader.go:125–145. -/
def baseTypeName : BaseTypeExpr → String × Bool
  | .ident name => (name, false)
  | .index base => baseTypeName base
  | .indexList base => baseTypeName base
  | .selector (.ident _) name => (name, true)
  | .selector _ _ => ("", false)
  | .paren base => baseTypeName base
  | .star base => baseTypeName base
  | .other => ("", false)

inductive TypeWrapper where
  | index | indexList | paren | star

def TypeWrapper.apply (wrapper : TypeWrapper) (base : BaseTypeExpr) : BaseTypeExpr :=
  match wrapper with
  | .index => .index base
  | .indexList => .indexList base
  | .paren => .paren base
  | .star => .star base

theorem baseTypeName_wrapped (wrappers : List TypeWrapper) (base : BaseTypeExpr) :
    baseTypeName (wrappers.foldr TypeWrapper.apply base) = baseTypeName base := by
  induction wrappers with
  | nil => rfl
  | cons wrapper rest ih =>
    cases wrapper <;> simpa [List.foldr, TypeWrapper.apply, baseTypeName] using ih

theorem baseTypeName_ident (name : String) :
    baseTypeName (.ident name) = (name, false) := rfl

theorem baseTypeName_selector (receiver : BaseTypeExpr) (name : String) :
    baseTypeName (.selector receiver name) =
      (if (match receiver with | .ident _ => true | _ => false)
       then (name, true) else ("", false)) := by
  cases receiver <;> rfl

theorem baseTypeName_other :
    baseTypeName .other = ("", false) := rfl

end GoLean.Go.Doc

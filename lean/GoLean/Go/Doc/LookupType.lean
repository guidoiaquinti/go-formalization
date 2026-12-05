namespace GoLean.Go.Doc

abbrev LookupTypeName := List Nat
abbrev ReaderTypeMap := LookupTypeName → Option (Option Nat)

structure NewNamedType where
  name : LookupTypeName
  doc : List Nat
  hasDecl : Bool
  isEmbedded : Bool
  isStruct : Bool
  embedded : Option (List Nat)
  values : Option (List Nat)
  funcs : Option (List Nat)
  methods : Option (List Nat)

inductive LookupTypeResult where
  | nil
  | existing (identity : Nat)
  | inserted (entry : NewNamedType)

/-- Go 1.27.0, src/go/doc/reader.go:209–225. A present map entry may
contain a nil pointer. An inserted object is fresh, and its name is
also the sole key written in the map. -/
def lookupType (name : LookupTypeName) (receiver : Option (Option ReaderTypeMap)) :
    Except Unit LookupTypeResult :=
  if name == [] || name == [95] then .ok .nil else
    match receiver with
    | none | some none => .error ()
    | some (some types) =>
      match types name with
      | some found => .ok (found.elim .nil .existing)
      | none => .ok (.inserted ⟨name, [], false, false, false, some [], none, some [], some []⟩)

theorem lookupType_ignored (receiver : Option (Option ReaderTypeMap)) :
    lookupType [] receiver = .ok .nil ∧ lookupType [95] receiver = .ok .nil :=
  ⟨rfl, rfl⟩

theorem lookupType_spec (name : LookupTypeName) (receiver : Option (Option ReaderTypeMap))
    (nonempty : name ≠ []) (nonblank : name ≠ [95]) :
    lookupType name receiver =
      match receiver with
      | none | some none => .error ()
      | some (some types) =>
        match types name with
        | some none => .ok .nil
        | some (some identity) => .ok (.existing identity)
        | none =>
          .ok (.inserted ⟨name, [], false, false, false, some [], none, some [], some []⟩) := by
  simp [lookupType, nonempty, nonblank]
  rcases receiver with _ | (_ | types)
  · rfl
  · rfl
  · cases seen : types name with
    | none => simp [seen]
    | some found => cases found <;> simp [seen]

end GoLean.Go.Doc

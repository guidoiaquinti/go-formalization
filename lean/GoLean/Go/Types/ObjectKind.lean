namespace GoLean.Go.Types.ObjectKind

inductive Object where
  | unknown
  | packageName
  | constant
  | typeName (present alias parameter : Bool)
  | variable (present : Bool) (kind : Nat)
  | function (present receiver : Bool)
  | label
  | builtin
  | untypedNil

def varKindName : Nat → String
  | 1 => "package-level variable"
  | 2 => "local variable"
  | 3 => "receiver"
  | 4 => "parameter"
  | 5 => "result variable"
  | 6 => "struct field"
  | _ => "unknown symbol"

/-- Go 1.27.0, go/types/object.go:679–725. Project the dynamic
object tag and the metadata consumed by each selected branch. -/
def objectKind : Object → Except Unit String
  | .unknown => .ok "unknown symbol"
  | .packageName => .ok "package name"
  | .constant => .ok "constant"
  | .typeName false _ _ | .variable false _ | .function false _ => .error ()
  | .typeName true alias parameter =>
    .ok (if alias then "type alias" else if parameter then "type parameter" else "defined type")
  | .variable true kind => .ok (varKindName kind)
  | .function true receiver => .ok (if receiver then "method" else "function")
  | .label => .ok "label"
  | .builtin => .ok "built-in function"
  | .untypedNil => .ok "untyped nil"

theorem alias_precedes_parameter (parameter : Bool) :
    objectKind (.typeName true true parameter) = .ok "type alias" := rfl

theorem named_type_outcomes :
    objectKind (.typeName true false true) = .ok "type parameter" ∧
    objectKind (.typeName true false false) = .ok "defined type" := ⟨rfl, rfl⟩

theorem variable_outcomes :
    (List.range 7).map (fun kind => objectKind (.variable true kind)) =
      (["unknown symbol", "package-level variable", "local variable", "receiver",
        "parameter", "result variable", "struct field"].map Except.ok) := rfl

theorem unknown_variable (kind : Nat) (outside : 6 < kind) :
    objectKind (.variable true kind) = .ok "unknown symbol" := by
  obtain ⟨rest, rfl⟩ : ∃ rest, kind = rest + 7 := ⟨kind - 7, by omega⟩
  rfl

theorem function_outcomes :
    objectKind (.function true true) = .ok "method" ∧
    objectKind (.function true false) = .ok "function" := ⟨rfl, rfl⟩

theorem dereferenced_nil (alias param recv : Bool) (kind : Nat) :
    objectKind (.typeName false alias param) = .error () ∧
    objectKind (.variable false kind) = .error () ∧
    objectKind (.function false recv) = .error () := ⟨rfl, rfl, rfl⟩

theorem fixed_tags :
    ([.unknown, .packageName, .constant, .label, .builtin, .untypedNil] : List Object).map objectKind =
      (["unknown symbol", "package name", "constant", "label", "built-in function", "untyped nil"].map Except.ok) := rfl

end GoLean.Go.Types.ObjectKind

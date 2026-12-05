namespace GoLean.Go.Types.IdenticalIgnoreTags

/-- Node kind and attributes contain canonical basic or named identities,
container dimensions, or field name, package and embedding information.
A struct's ordered children are field nodes. Named identities are leaves. -/
inductive Tree where
  | node (kind attr : Nat) (tag : Nat) (children : List Tree)

/-- The shared comparison key for Go 1.27.0 src/go/types/api_predicates.go:88–99
and predicates.go:255–329. The tree contains alias-resolved, acyclic types
with canonical field identities and explicitly represented order. -/
def typeKey (ignoreTags : Bool) : Tree → List Nat
  | .node kind attr tag children =>
    [kind, attr, if ignoreTags then 0 else tag, children.length] ++
      children.attach.flatMap fun child => typeKey ignoreTags child.val
termination_by t => sizeOf t
decreasing_by
  have smaller := List.sizeOf_lt_of_mem child.property
  decreasing_tactic

/-- The zero-value Go comparer keeps struct tags. -/
def identical (x y : Tree) : Bool :=
  typeKey false x == typeKey false y

theorem identical_rootTag (kind attr first second : Nat) (children : List Tree) :
    identical (.node kind attr first children) (.node kind attr second children) =
      (first == second) := by
  by_cases same : first = second <;> simp [identical, typeKey, same]

def identicalIgnoreTags (x y : Tree) : Bool :=
  typeKey true x == typeKey true y

theorem identicalIgnoreTags_rootTag (kind attr first second : Nat) (children : List Tree) :
    identicalIgnoreTags (.node kind attr first children) (.node kind attr second children) = true := by
  simp [identicalIgnoreTags, typeKey]

end GoLean.Go.Types.IdenticalIgnoreTags

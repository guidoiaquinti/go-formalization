import Init.Data.List.Lex

namespace GoLean.Go.Types.ObjectCmp

structure Object where
  identity : Nat
  exported : Bool
  name : List UInt8
  packagePath : Option (List UInt8)

def byteOrder (left right : List UInt8) : Ordering :=
  if left == right then .eq
  else if left.lex right then .lt else .gt

/-- Go 1.27.0, go/types/object.go:160–202.
Compare object identity, nilness, exported status, and bytewise name.
Only tied unexported names read the package path. -/
def cmp (left right : Option Object) : Except Unit Ordering :=
  match left, right with
  | none, none => .ok .eq
  | none, some _ => .ok .lt
  | some _, none => .ok .gt
  | some a, some b =>
    if a.identity == b.identity then .ok .eq
    else if a.exported != b.exported then .ok (if a.exported then .lt else .gt)
    else if a.name != b.name then .ok (byteOrder a.name b.name)
    else if a.exported then .ok .eq
    else
      match a.packagePath, b.packagePath with
      | some x, some y => .ok (byteOrder x y)
      | _, _ => .error ()

theorem nil_order (object : Object) :
    cmp none none = .ok .eq ∧ cmp none (some object) = .ok .lt ∧
      cmp (some object) none = .ok .gt := by
  exact ⟨rfl, rfl, rfl⟩

theorem same_object (object : Object) :
    cmp (some object) (some object) = .ok .eq := by
  simp [cmp]

theorem exported_first (a b : Object) (distinct : a.identity ≠ b.identity)
    (exported : a.exported = true) (unexported : b.exported = false) :
    cmp (some a) (some b) = .ok .lt := by
  simp [cmp, distinct, exported, unexported]

theorem unexported_after_exported (a b : Object) (distinct : a.identity ≠ b.identity)
    (unexported : a.exported = false) (exported : b.exported = true) :
    cmp (some a) (some b) = .ok .gt := by
  simp [cmp, distinct, unexported, exported]

theorem different_name (a b : Object) (distinct : a.identity ≠ b.identity)
    (sameExport : a.exported = b.exported) (different : a.name ≠ b.name) :
    cmp (some a) (some b) = .ok (byteOrder a.name b.name) := by
  simp [cmp, distinct, sameExport, different]

theorem bytewise_name_order (a b : Object) (distinct : a.identity ≠ b.identity)
    (sameExport : a.exported = b.exported) (different : a.name ≠ b.name) :
    cmp (some a) (some b) = .ok (if a.name < b.name then .lt else .gt) := by
  rw [different_name a b distinct sameExport different]
  simp [byteOrder, different]

theorem exported_names_tie (a b : Object) (distinct : a.identity ≠ b.identity)
    (left : a.exported = true) (right : b.exported = true) (sameName : a.name = b.name) :
    cmp (some a) (some b) = .ok .eq := by
  simp [cmp, distinct, left, right, sameName]

theorem unexported_names_tie (a b : Object) (distinct : a.identity ≠ b.identity)
    (left : a.exported = false) (right : b.exported = false) (sameName : a.name = b.name) :
    cmp (some a) (some b) =
      match a.packagePath, b.packagePath with
      | some x, some y => .ok (byteOrder x y)
      | _, _ => .error () := by
  simp [cmp, distinct, left, right, sameName]

theorem bytewise_package_order (a b : Object) (leftPath rightPath : List UInt8)
    (distinct : a.identity ≠ b.identity)
    (left : a.exported = false) (right : b.exported = false) (sameName : a.name = b.name)
    (leftPresent : a.packagePath = some leftPath) (rightPresent : b.packagePath = some rightPath) :
    cmp (some a) (some b) =
      .ok (if leftPath = rightPath then .eq else if leftPath < rightPath then .lt else .gt) := by
  rw [unexported_names_tie a b distinct left right sameName, leftPresent, rightPresent]
  simp [byteOrder]

end GoLean.Go.Types.ObjectCmp

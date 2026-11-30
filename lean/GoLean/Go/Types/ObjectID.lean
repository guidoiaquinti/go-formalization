import GoLean.Go.Types.ObjectUpperData
import GoLean.Strings.EqualFold

namespace GoLean.Go.Types.ObjectID

abbrev Bytes := List Nat
abbrev PackagePath := Option Bytes

private def containsUpper (rune : Nat) (lo hi : Nat) : Nat → Bool
  | 0 => false
  | fuel + 1 =>
    if lo < hi then
      let mid := (lo + hi) / 2
      match upperRanges[mid]? with
      | none => false
      | some (first, last) =>
        if rune < first then containsUpper rune lo mid fuel
        else if last < rune then containsUpper rune (mid + 1) hi fuel
        else true
    else false

/-- go/types/object.go:69 decodes exactly the first rune and checks its uppercase category. -/
def isExported (name : Bytes) : Bool :=
  let (rune, _) := GoLean.Unicode.Utf8.decodeRuneInString name
  containsUpper rune 0 upperRanges.size upperRanges.size

/-- go/types/object.go:76 substitutes "_" for a nil or empty package path. -/
def id (pkg : PackagePath) (name : Bytes) : Bytes :=
  if isExported name then name else
    let path := pkg.getD []
    let qualifier := if path.isEmpty then [95] else path
    qualifier ++ [46] ++ name

structure Object where
  package : PackagePath
  name : Bytes

def objectExported (obj : Object) := isExported obj.name
def objectId (obj : Object) := id obj.package obj.name

/-- go/types/predicates.go:226 compares nilness first then path, ignoring pointer identity. -/
def samePkg (a b : PackagePath) : Bool :=
  match a, b with
  | none, none => true
  | some x, some y => x == y
  | _, _ => false

/-- go/types/object.go:139 bypasses package checks after a successful Unicode fold. -/
def sameId (obj : Object) (pkg : PackagePath) (name : Bytes) (fold : Bool) : Bool :=
  if fold && GoLean.Strings.equalFold obj.name name then true
  else if obj.name != name then false
  else if objectExported obj then true
  else samePkg obj.package pkg

theorem isExported_ascii_suffix (lead : Nat) (a b : Bytes) (ascii : lead < 128) :
    isExported (lead :: a) = isExported (lead :: b) := by
  rw [isExported, isExported, GoLean.Unicode.Utf8.decodeRuneInString_ascii lead a ascii,
    GoLean.Unicode.Utf8.decodeRuneInString_ascii lead b ascii]

theorem id_exported (pkg : PackagePath) (name : Bytes) (h : isExported name = true) :
    id pkg name = name := by simp [id, h]

theorem id_no_package (name : Bytes) (h : isExported name = false) :
    id none name = [95, 46] ++ name := by simp [id, h]

theorem objectExported_name (pkg : PackagePath) (name : Bytes) :
    objectExported ⟨pkg, name⟩ = isExported name := rfl

theorem objectId_fields (pkg : PackagePath) (name : Bytes) :
    objectId ⟨pkg, name⟩ = id pkg name := rfl

theorem samePkg_path (a b : Bytes) : samePkg (some a) (some b) = (a == b) := rfl
theorem samePkg_nil_empty : samePkg none (some []) = false := rfl

theorem sameId_fold (obj : Object) (pkg : PackagePath) (name : Bytes)
    (h : GoLean.Strings.equalFold obj.name name = true) :
    sameId obj pkg name true = true := by simp [sameId, h]

theorem sameId_unexported (obj : Object) (pkg : PackagePath)
    (h : objectExported obj = false) :
    sameId obj pkg obj.name false = samePkg obj.package pkg := by simp [sameId, h]

end GoLean.Go.Types.ObjectID

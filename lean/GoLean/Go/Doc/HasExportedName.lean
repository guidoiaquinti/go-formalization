import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc

abbrev IdentifierName := List Nat

private def exportedIdentifier (name : IdentifierName) : Bool :=
  let (rune, _) := GoLean.Unicode.Utf8.decodeRuneInString name
  GoLean.Unicode.Classification.isUpper (Int.ofNat rune)

/-- Go 1.27.0, src/go/doc/exports.go:71–78. A nil identifier panics
if reached. The scan stops before inspecting later entries once it
finds an exported name. -/
def hasExportedName : List (Option IdentifierName) → Except Unit Bool
  | [] => .ok false
  | none :: _ => .error ()
  | some name :: rest =>
    if exportedIdentifier name then .ok true else hasExportedName rest

private def decisiveIdentifier : Option IdentifierName → Bool
  | none => true
  | some name => exportedIdentifier name

/-- Only the first exported or nil identifier determines the outcome. -/
theorem hasExportedName_first (names : List (Option IdentifierName)) :
    hasExportedName names =
      match names.find? decisiveIdentifier with
      | none => .ok false
      | some none => .error ()
      | some (some _) => .ok true := by
  induction names with
  | nil => rfl
  | cons name tail ih =>
    cases name with
    | none => rfl
    | some name =>
      by_cases exported : exportedIdentifier name = true <;>
        simp [hasExportedName, decisiveIdentifier, exported, ih]

theorem hasExportedName_valid (names : List IdentifierName) :
    hasExportedName (names.map some) = .ok (names.any exportedIdentifier) := by
  induction names with
  | nil => rfl
  | cons name tail ih =>
    by_cases exported : exportedIdentifier name = true <;>
      simp [hasExportedName, exported, ih]

end GoLean.Go.Doc

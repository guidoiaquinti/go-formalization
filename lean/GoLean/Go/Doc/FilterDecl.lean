import GoLean.Go.Doc.FilterSpecList

namespace GoLean.Go.Doc

structure DeclSpecs where
  constant : Bool
  backing : Option (List ListSpec)
  length : Nat

inductive ExportDecl where
  | gen (declaration : Option DeclSpecs)
  | func (name : Option (Option IdentifierName))
  | other

structure DeclFilterResult where
  keep : Except Unit Bool
  writeback : Option Nat
  delegated : Option FilterSpecListResult

/-- Go 1.27.0, src/go/doc/exports.go:299–312. The type switch
    distinguishes nil interfaces from nil pointers of the handled types.
    A general declaration installs the returned slice header after the
    list call finishes. Slot writes already made by the delegate survive
    a panic, with no header writeback. -/
def filterDecl (decl : ExportDecl) (filter : ListSpec → Option Bool) : DeclFilterResult :=
  match decl with
  | .gen none | .func none => ⟨.error (), none, none⟩
  | .gen (some specs) =>
    let filtered := filterSpecList specs.constant specs.backing specs.length filter
    if filtered.panicked then ⟨.error (), none, some filtered⟩
    else ⟨.ok (filtered.length != 0), some filtered.length, some filtered⟩
  | .func (some name) => ⟨hasExportedName [name], none, none⟩
  | .other => ⟨.ok false, none, none⟩

theorem filterDecl_gen (specs : DeclSpecs) (filter : ListSpec → Option Bool) :
    let filtered := filterSpecList specs.constant specs.backing specs.length filter
    let result := filterDecl (.gen (some specs)) filter
    result.delegated = some filtered ∧
      (filtered.panicked = true → result.keep = .error () ∧ result.writeback = none) ∧
      (filtered.panicked = false →
        result.keep = .ok (decide (0 < filtered.length)) ∧ result.writeback = some filtered.length) := by
  cases failed : (filterSpecList specs.constant specs.backing specs.length filter).panicked with
  | true => simp [filterDecl, failed]
  | false =>
    cases h : (filterSpecList specs.constant specs.backing specs.length filter).length <;>
      simp [filterDecl, failed, h]

theorem filterDecl_func (name : IdentifierName) (filter : ListSpec → Option Bool) :
    filterDecl (.func (some (some name))) filter =
      ⟨.ok (GoLean.Unicode.Classification.isUpper
        (Int.ofNat (GoLean.Unicode.Utf8.decodeRuneInString name).1)), none, none⟩ := by
  change (⟨hasExportedName ([name].map some), none, none⟩ : DeclFilterResult) = _
  rw [hasExportedName_valid]
  simp only [List.any_cons, List.any_nil, Bool.or_false]
  rfl

theorem filterDecl_nilAndOther (filter : ListSpec → Option Bool) :
    filterDecl (.gen none) filter = ⟨.error (), none, none⟩ ∧
    filterDecl (.func none) filter = ⟨.error (), none, none⟩ ∧
    filterDecl (.func (some none)) filter = ⟨.error (), none, none⟩ ∧
    filterDecl .other filter = ⟨.ok false, none, none⟩ := ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Go.Doc

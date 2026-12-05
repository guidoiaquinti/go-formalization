import GoLean.Text.Template.Parse.NewTree

namespace GoLean.Text.Template.Parse

abbrev CopyRoot := Nat → Except Unit Nat

/-- Go 1.27.0, src/text/template/parse/parse.go:61–73.
CopyList returns nil for a nil root. The new tree retains the selected
metadata and uses the zero values for omitted fields. -/
def parseTreeCopy (tree : Option NewParseTree) (copyRoot : CopyRoot) :
    Except Unit (Option NewParseTree) := do
  let some old := tree | return none
  let root ← old.state.root.mapM copyRoot
  let state : ParseTreeState := {
    parseName := old.state.parseName
    root := root
    text := old.state.text
    leftDelim := old.state.leftDelim
    rightDelim := old.state.rightDelim
  }
  return some ⟨old.name, none, state, old.identity + 1⟩

theorem parseTreeCopy_nil (copyRoot : CopyRoot) : parseTreeCopy none copyRoot = .ok none := rfl

theorem parseTreeCopy_fields (old : NewParseTree) (copyRoot : CopyRoot) :
    parseTreeCopy (some old) copyRoot =
      (match old.state.root with
      | none => Except.ok none
      | some root => (copyRoot root).map some).map fun root =>
        some ⟨old.name, none, ⟨old.state.parseName, root, 0, old.state.text, none,
          [⟨0, 0, [], 0⟩, ⟨0, 0, [], 0⟩, ⟨0, 0, [], 0⟩], 0, none, none, 0, 0, 0,
          old.state.leftDelim, old.state.rightDelim⟩, old.identity + 1⟩ := by
  cases h : old.state.root with
  | none => simp [parseTreeCopy, h, Option.mapM] <;> rfl
  | some root => cases hcopy : copyRoot root <;> simp [parseTreeCopy, h, hcopy, Option.mapM] <;> rfl

structure TreeBackupState (width : Nat) (α : Type) where
  peekCount : BitVec width
  untouched : α

/-- Go 1.27.0, src/text/template/parse/parse.go:97–100.
No token slots are read or touched. Native int arithmetic wraps at its
word width, independently of valid lookahead bounds. -/
def parseTreeBackup (tree : Option (TreeBackupState width α)) : Option (TreeBackupState width α) :=
  tree.map fun old => {old with peekCount := old.peekCount + 1}

theorem parseTreeBackup_spec (tree : Option (TreeBackupState width α)) :
    parseTreeBackup tree =
      match tree with
      | none => none
      | some old => some ⟨old.peekCount + 1, old.untouched⟩ := by
  cases tree <;> rfl

end GoLean.Text.Template.Parse

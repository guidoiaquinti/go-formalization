namespace GoLean.Text.Template.Parse

/-- The three token slots are ordered by their index in the Go array.
Token payloads and unrelated fields are opaque to both methods. -/
structure BackupTokensState (token other : Type) where
  slotZero : token
  slotOne : token
  slotTwo : token
  peekCount : Int
  untouched : other

/-- Go 1.27.0, src/text/template/parse/parse.go:102–107. -/
def parseTreeBackup2 (tree : Option (BackupTokensState token other)) (t1 : token) :
    Option (BackupTokensState token other) :=
  tree.map fun old => {old with slotOne := t1, peekCount := 2}

/-- Go 1.27.0, src/text/template/parse/parse.go:109–115.
The positional arguments arrive in reverse order of their destinations. -/
def parseTreeBackup3 (tree : Option (BackupTokensState token other)) (t2 t1 : token) :
    Option (BackupTokensState token other) :=
  tree.map fun old => {old with slotOne := t1, slotTwo := t2, peekCount := 3}

theorem parseTreeBackup2_spec (tree : Option (BackupTokensState token other)) (t1 : token) :
    parseTreeBackup2 tree t1 =
      match tree with
      | none => none
      | some old => some ⟨old.slotZero, t1, old.slotTwo, 2, old.untouched⟩ := by
  cases tree <;> rfl

theorem parseTreeBackup3_spec (tree : Option (BackupTokensState token other)) (t2 t1 : token) :
    parseTreeBackup3 tree t2 t1 =
      match tree with
      | none => none
      | some old => some ⟨old.slotZero, t1, t2, 3, old.untouched⟩ := by
  cases tree <;> rfl

end GoLean.Text.Template.Parse

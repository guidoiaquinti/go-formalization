namespace GoLean.Encoding.Json.WhitespaceOptions

structure Options where
  multiline : Option Bool
  afterColon : Option Bool
  afterComma : Option Bool
  indentPresent : Bool
  indent : List Nat
  indentPrefix : List Nat

def initializeMultiline (s : Options) : Options :=
  { s with
    afterColon := some (s.afterColon.getD true)
    afterComma := some (s.afterComma.getD false)
    indentPresent := true
    indent := if s.indentPresent then s.indent else [9] }

def changedWhitespace (before after : Options) : Bool :=
  before.multiline.getD false != after.multiline.getD false ||
  before.afterColon.getD false != after.afterColon.getD false ||
  before.afterComma.getD false != after.afterComma.getD false ||
  (after.multiline.getD false && (before.indent != after.indent || before.indentPrefix != after.indentPrefix))

theorem initializeMultiline_preservesExplicitFalse (s : Options) (h : s.afterColon = some false) :
    (initializeMultiline s).afterColon = some false := by simp [initializeMultiline, h]

theorem changedWhitespace_withoutMultiline :
    changedWhitespace ⟨none, none, none, false, [9], []⟩
      ⟨some false, some false, some false, true, [], [32]⟩ = false := rfl

end GoLean.Encoding.Json.WhitespaceOptions

namespace GoLean.Encoding.Base32

structure Config where
  alphabet : List Nat
  hasSymbol : Nat → Bool
  pad : Int

/-- Go 1.27.0 encoding/base32/base32.go:100–109. The decoder map lookup
is projected as a predicate that distinguishes index 255 from a valid index. -/
def withPadding (config : Config) (padding : Int) : Except Nat Config :=
  if padding < -1 ∨ padding = 13 ∨ padding = 10 ∨ padding > 255 then .error 1
  else if padding != -1 && config.hasSymbol padding.toNat then .error 2
  else .ok { config with pad := padding }

theorem withPadding_disable (config : Config) :
    withPadding config (-1) = .ok { config with pad := -1 } := by
  simp [withPadding]

theorem withPadding_invalid (config : Config) (padding : Int)
    (invalid : padding < -1 ∨ padding = 13 ∨ padding = 10 ∨ padding > 255) :
    withPadding config padding = .error 1 := by
  simp [withPadding, invalid]

theorem withPadding_collision (config : Config) (padding : Int)
    (valid : ¬ (padding < -1 ∨ padding = 13 ∨ padding = 10 ∨ padding > 255))
    (enabled : padding ≠ -1) (member : config.hasSymbol padding.toNat = true) :
    withPadding config padding = .error 2 := by
  simp [withPadding, valid, enabled, member]

theorem withPadding_preserves (config next : Config) (padding : Int)
    (success : withPadding config padding = .ok next) :
    next.alphabet = config.alphabet ∧ next.hasSymbol = config.hasSymbol ∧ next.pad = padding := by
  unfold withPadding at success
  split at success
  · contradiction
  · split at success
    · contradiction
    · cases success
      exact ⟨rfl,rfl,rfl⟩

end GoLean.Encoding.Base32

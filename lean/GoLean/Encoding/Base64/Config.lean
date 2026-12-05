namespace GoLean.Encoding.Base64

structure Config where
  alphabet : List Nat
  hasSymbol : Nat → Bool
  pad : Int
  strictMode : Bool

/-- Go 1.27.0 encoding/base64/base64.go:96–105. The decoder map lookup
is projected as a predicate that distinguishes index 255 from a valid index. -/
def withPadding (config : Config) (padding : Int) : Except Nat Config :=
  if padding < -1 ∨ padding = 13 ∨ padding = 10 ∨ padding > 255 then .error 1
  else if padding != -1 && config.hasSymbol padding.toNat then .error 2
  else .ok { config with pad := padding }

/-- Go 1.27.0 encoding/base64/base64.go:113–116. -/
def strict (config : Config) : Config :=
  { config with strictMode := true }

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

theorem strict_fields (config : Config) :
    (strict config).alphabet = config.alphabet ∧
    (strict config).hasSymbol = config.hasSymbol ∧
    (strict config).pad = config.pad ∧ (strict config).strictMode = true :=
  ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Encoding.Base64

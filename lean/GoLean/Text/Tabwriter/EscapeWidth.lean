import GoLean.Unicode.Utf8.RuneCount

namespace GoLean.Text.Tabwriter

open GoLean.Unicode.Utf8 (runeCount)

structure WidthState where
  width : Int
  pos : Int
  closer : Nat
  deriving DecidableEq

private def wrapInt (bits : Nat) (value : Int) : Int :=
  (BitVec.ofInt bits value).toInt

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:416–419.
None represents the slice-bounds panic before any state is changed. -/
def updateWidth (bits : Nat) (state : WidthState) (buffer : List Nat) : Option WidthState :=
  if 0 ≤ state.pos ∧ state.pos ≤ buffer.length then
    some { state with
      width := wrapInt bits (state.width + runeCount (buffer.drop state.pos.toNat))
      pos := buffer.length }
  else none

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:445–458. -/
def endEscape (bits : Nat) (strip : Bool) (state : WidthState) (buffer : List Nat) :
    Option WidthState := do
  let width ←
    if state.closer = 255 then do
      let updated ← updateWidth bits state buffer
      pure (if strip then updated.width else wrapInt bits (updated.width - 2))
    else if state.closer = 59 then pure (wrapInt bits (state.width + 1))
    else pure state.width
  return ⟨width, buffer.length, 0⟩

theorem updateWidth_valid (bits : Nat) (state : WidthState) (buffer : List Nat)
    (bounds : 0 ≤ state.pos ∧ state.pos ≤ buffer.length) :
    updateWidth bits state buffer =
      some ⟨wrapInt bits (state.width + runeCount (buffer.drop state.pos.toNat)),
        buffer.length, state.closer⟩ := by
  simp [updateWidth, bounds]

theorem endEscape_entity (bits : Nat) (strip : Bool) (state : WidthState) (buffer : List Nat)
    (entity : state.closer = 59) :
    endEscape bits strip state buffer = some ⟨wrapInt bits (state.width + 1), buffer.length, 0⟩ := by
  simp [endEscape, entity]

theorem endEscape_delimiter (bits : Nat) (strip : Bool) (state : WidthState) (buffer : List Nat)
    (delimiter : state.closer = 255) :
    endEscape bits strip state buffer =
      (updateWidth bits state buffer).map
        (fun updated => ⟨if strip then updated.width else wrapInt bits (updated.width - 2),
          buffer.length, 0⟩) := by
  cases h : updateWidth bits state buffer <;> simp [endEscape, delimiter, h]

end GoLean.Text.Tabwriter

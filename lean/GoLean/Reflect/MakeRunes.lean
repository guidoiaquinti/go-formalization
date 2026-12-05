import GoLean.Reflect.MakeBytes

namespace GoLean.Reflect

structure MadeRunes where
  header : Option ByteSliceHeader
  target : Nat
  flags : Nat

/-- Go 1.27.0 reflect/value.go:3576–3581 and setRunes. Reuse the
element-independent slice header projection. The new value stores the
input header, clears addressability, and adds the supplied permissions. -/
def makeRunes (readOnly : Bool) (source : Option ByteSliceHeader) (target : Nat) : MadeRunes :=
  let allocated := 23 ||| 128 ||| 256
  let cleared := allocated ^^^ (allocated &&& 256)
  let permission := if readOnly then 32 else 0
  ⟨source, target, cleared ||| permission⟩

def runeSliceRead (header : Option ByteSliceHeader) (storage : Nat → Nat → Int)
    (position : Nat) : Option Int := do
  let slice ← header
  if position < slice.length then
    some (storage slice.backing (slice.offset + position))
  else none

theorem makeRunes_result (readOnly : Bool) (source : Option ByteSliceHeader) (target : Nat) :
    makeRunes readOnly source target = ⟨source, target, if readOnly then 183 else 151⟩ := by
  cases readOnly <;> rfl

theorem makeRunes_alias (readOnly : Bool) (source : ByteSliceHeader) (target : Nat)
    (storage : Nat → Nat → Int) (position : Nat) (inside : position < source.length) :
    runeSliceRead (makeRunes readOnly (some source) target).header storage position =
      some (storage source.backing (source.offset + position)) := by
  simp [makeRunes, runeSliceRead, inside]

end GoLean.Reflect

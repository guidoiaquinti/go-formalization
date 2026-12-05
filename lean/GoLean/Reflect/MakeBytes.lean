namespace GoLean.Reflect

structure ByteSliceHeader where
  backing : Nat
  offset : Nat
  length : Nat
  capacity : Nat

structure MadeBytes where
  header : Option ByteSliceHeader
  target : Nat
  flags : Nat

/-- Go 1.27.0 reflect/value.go:3569–3574 and SetBytes. Store the slice
header as is, including the shared backing identity, then remove the
addressable bit and add the normalized read-only permission. -/
def makeBytes (readOnly : Bool) (source : Option ByteSliceHeader) (target : Nat) : MadeBytes :=
  let allocated := 23 ||| 128 ||| 256
  let cleared := allocated ^^^ (allocated &&& 256)
  let permission := if readOnly then 32 else 0
  ⟨source, target, cleared ||| permission⟩

/-- Read a slice element from the current backing storage. The backing
identity also determines which writes a second view can observe. -/
def byteSliceRead (header : Option ByteSliceHeader) (storage : Nat → Nat → UInt8)
    (position : Nat) : Option UInt8 := do
  let slice ← header
  if position < slice.length then
    some (storage slice.backing (slice.offset + position))
  else none

theorem makeBytes_result (readOnly : Bool) (source : Option ByteSliceHeader) (target : Nat) :
    makeBytes readOnly source target = ⟨source, target, if readOnly then 183 else 151⟩ := by
  cases readOnly <;> rfl

theorem makeBytes_alias (readOnly : Bool) (source : ByteSliceHeader) (target : Nat)
    (updated : Nat → Nat → UInt8) (position : Nat) (live : position < source.length) :
    byteSliceRead (makeBytes readOnly (some source) target).header updated position =
      some (updated source.backing (source.offset + position)) := by
  simp [makeBytes, byteSliceRead, live]

end GoLean.Reflect

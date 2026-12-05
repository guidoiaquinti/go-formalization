import GoLean.Strings.Substring
import GoLean.Unicode.Utf8.DecodeRune
import GoLean.Unicode.Utf8.DecodeLastRune

namespace GoLean.Regexp

structure MemoryInput where
  bytes : List Nat

structure MemoryPrefix where
  asBytes : List Nat
  asString : List Nat

private def prefixMatch (text key : List Nat) : Bool := text.take key.length == key
private def indexAt (text key : List Nat) (position : Int) : Except Unit Int :=
  if position < 0 || text.length < position.toNat then .error ()
  else .ok (((GoLean.Strings.index (text.drop position.toNat) key).map Int.ofNat).getD (-1))

private def stepAt (text : List Nat) (position : Int) : Except Unit (Int × Nat) :=
  if position < 0 then .error ()
  else if position.toNat < text.length then
    let (rune, width) := GoLean.Unicode.Utf8.decodeRune (text.drop position.toNat)
    .ok (rune, width)
  else .ok (-1, 0)

private def contextAt (text : List Nat) (position : Int) : Nat :=
  let before := if 0 < position && position.toNat ≤ text.length then
    (GoLean.Unicode.Utf8.decodeLastRune (text.take position.toNat)).1 else 0xffffffff
  let after := if 0 ≤ position && position.toNat < text.length then
    (GoLean.Unicode.Utf8.decodeRune (text.drop position.toNat)).1 else 0xffffffff
  before * 2^32 + after

namespace InputBytes

/-- Go 1.27.0 src/regexp/regexp.go:428–430. Byte slices permit prefix checks. -/
def canCheckPrefix (_ : MemoryInput) : Bool := true

theorem canCheckPrefix_true (input : MemoryInput) : canCheckPrefix input = true := rfl

/-- Go 1.27.0 src/regexp/regexp.go:432–434. Uses the stored byte prefix. -/
def hasPrefix (input : MemoryInput) (key : MemoryPrefix) : Bool := prefixMatch input.bytes key.asBytes

theorem hasPrefix_empty (input : MemoryInput) (key : MemoryPrefix) (empty : key.asBytes = []) :
    hasPrefix input key = true := by simp [hasPrefix, prefixMatch, empty]

/-- Go 1.27.0 src/regexp/regexp.go:436–438. A successful index is relative
to the sliced input, and outside slice bounds panics. -/
def index (input : MemoryInput) (key : MemoryPrefix) (position : Int) : Except Unit Int :=
  indexAt input.bytes key.asBytes position

theorem index_negative (input : MemoryInput) (key : MemoryPrefix) (position : Int) (h : position < 0) :
    index input key position = .error () := by simp [index, indexAt, h]

/-- Go 1.27.0 src/regexp/regexp.go:421–426. Decode at an in-range byte
position, using the end sentinel at or beyond the end. -/
def step (input : MemoryInput) (position : Int) : Except Unit (Int × Nat) := stepAt input.bytes position

theorem step_end (input : MemoryInput) : step input input.bytes.length = .ok (-1, 0) := by
  simp [step, stepAt]

/-- Go 1.27.0 src/regexp/regexp.go:440–451 and src/regexp/exec.go:124–126.
Encode the two neighboring runes in the high and low 32 bits. -/
def context (input : MemoryInput) (position : Int) : Nat := contextAt input.bytes position

theorem context_negative (input : MemoryInput) (position : Int) (h : position < 0) :
    context input position = 0xffffffffffffffff := by
  simp [context, contextAt, show ¬ 0 < position by omega, show ¬ 0 ≤ position by omega]

end InputBytes

namespace InputString

/-- Go 1.27.0 src/regexp/regexp.go:391–393. Strings permit prefix checks. -/
def canCheckPrefix (_ : MemoryInput) : Bool := true
theorem canCheckPrefix_true (input : MemoryInput) : canCheckPrefix input = true := rfl

/-- Go 1.27.0 src/regexp/regexp.go:395–397. Uses the stored string prefix. -/
def hasPrefix (input : MemoryInput) (key : MemoryPrefix) : Bool := prefixMatch input.bytes key.asString
theorem hasPrefix_empty (input : MemoryInput) (key : MemoryPrefix) (empty : key.asString = []) :
    hasPrefix input key = true := by simp [hasPrefix, prefixMatch, empty]

/-- Go 1.27.0 src/regexp/regexp.go:399–401. A string search uses byte
offsets and returns a suffix-relative index. -/
def index (input : MemoryInput) (key : MemoryPrefix) (position : Int) : Except Unit Int :=
  indexAt input.bytes key.asString position
theorem index_negative (input : MemoryInput) (key : MemoryPrefix) (position : Int) (h : position < 0) :
    index input key position = .error () := by simp [index, indexAt, h]

/-- Go 1.27.0 src/regexp/regexp.go:384–389. Decode the string at a byte offset. -/
def step (input : MemoryInput) (position : Int) : Except Unit (Int × Nat) := stepAt input.bytes position
theorem step_end (input : MemoryInput) : step input input.bytes.length = .ok (-1, 0) := by
  simp [step, stepAt]

/-- Go 1.27.0 src/regexp/regexp.go:403–414. Use the same packed context
on the bytes of a Go string, including malformed UTF-8. -/
def context (input : MemoryInput) (position : Int) : Nat := contextAt input.bytes position
theorem context_sameBytes (input : MemoryInput) (position : Int) :
    context input position = InputBytes.context input position := rfl

end InputString

end GoLean.Regexp

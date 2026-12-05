import Init

namespace GoLean.Regexp

private def metacharacters : List Nat :=
  [92, 46, 43, 42, 63, 40, 41, 124, 91, 93, 123, 125, 94, 36]

/-- Go 1.27.0 src/regexp/regexp.go:684–725. Find the first ASCII
metacharacter and copy the remaining bytes with literal escapes. -/
def quoteMeta (input : List Nat) : List Nat :=
  match input.findIdx? (fun b => metacharacters.contains b) with
  | none => input
  | some i =>
    input.take i ++ (input.drop i).flatMap fun b =>
      if metacharacters.contains b then [92, b] else [b]

theorem quoteMeta_plain (input : List Nat)
    (plain : input.findIdx? (fun b => metacharacters.contains b) = none) :
    quoteMeta input = input := by
  unfold quoteMeta
  rw [plain]

/-- Go 1.27.0 src/regexp/regexp.go:102–104. Some holds the stored
expression, and none models a nil receiver. -/
def regexpString (source : Option (List Nat)) : Except Unit (List Nat) :=
  match source with
  | some bytes => .ok bytes
  | none => .error ()

theorem regexpString_stored (source : List Nat) : regexpString (some source) = .ok source := rfl

structure AppendDestination where
  bytes : List Nat
  capacity : Option Nat

structure AppendedText where
  bytes : Option (List Nat)
  reused : Bool

/-- Go 1.27.0 src/regexp/regexp.go:1329–1331. Append the expression
to the existing byte prefix. Observe backing reuse only when the old
capacity is positive, and omit allocator-dependent growth capacity. -/
def regexpAppendText (source : Option (List Nat)) (destination : AppendDestination) :
    Except Unit AppendedText := do
  let stored ← regexpString source
  let combined := destination.bytes ++ stored
  let capacity := destination.capacity.getD 0
  let bytes := if destination.capacity.isNone && combined.isEmpty then none else some combined
  return ⟨bytes, capacity > 0 && combined.length ≤ capacity⟩

theorem regexpAppendText_nilPrefix (source : List Nat) :
    (regexpAppendText (some source) ⟨[], none⟩).map AppendedText.bytes =
      .ok (if source.isEmpty then none else some source) := by
  cases source <;> rfl

/-- Go 1.27.0 src/regexp/regexp.go:1337–1339. Marshal by appending
to a nil destination. -/
def regexpMarshalText (source : Option (List Nat)) : Except Unit AppendedText :=
  regexpAppendText source ⟨[], none⟩

theorem regexpMarshalText_appendNil (source : Option (List Nat)) :
    regexpMarshalText source = regexpAppendText source ⟨[], none⟩ := rfl

end GoLean.Regexp

import GoLean.Internal.Trace.Version

namespace GoLean.Internal.Trace.Version

private def space (b : Nat) : Bool := [9, 11, 12, 13, 32].contains b

private def skipSpace : List Nat → List Nat
  | [] => []
  | b :: rest => if space b then skipSpace rest else b :: rest

private def scanDigits (acc : Nat) : List Nat → Nat × List Nat
  | [] => (acc, [])
  | b :: rest =>
    if 48 ≤ b ∧ b ≤ 57 then scanDigits (10 * acc + (b - 48)) rest
    else (acc, b :: rest)

private def scanVersion (input : List Nat) : Option (BitVec 32 × List Nat) :=
  match skipSpace input with
  | [] => none
  | b :: rest =>
    if 48 ≤ b ∧ b ≤ 57 then
      let (value, tail) := scanDigits (b - 48) rest
      if value < 2^32 then some (BitVec.ofNat 32 value, tail) else none
    else none

private def discardSpace (input : List Nat) : Option (List Nat) :=
  match input with
  | b :: rest => if space b then some (skipSpace rest) else none
  | [] => none

private def scanHeader (input : List Nat) : Option (BitVec 32 × Bool) := do
  if input.take 2 != [103, 111] then none else
    let major ← discardSpace (input.drop 2)
    if major.take 2 != [49, 46] then none else
      let (version, tail) ← scanVersion (major.drop 2)
      let suffixMatches := (discardSpace tail).any
        (fun suffix => suffix.take 8 == [116, 114, 97, 99, 101, 0, 0, 0])
      some (version, suffixMatches)

/-- Go 1.27.0 internal/trace/version/version.go:67–83 and fmt/scan.go:
the ASCII byte-reader subset of the formatted scan and version check.
Codes are 0 for success, 1 for bad format and 2 for an unsupported version. -/
def readHeader (input : List Nat) : BitVec 32 × Nat :=
  match scanHeader input with
  | none => (0, 1)
  | some (version, false) => (version, 1)
  | some (version, true) => (version, if valid version then 0 else 2)

theorem readHeader_success_supported (input : List Nat)
    (success : (readHeader input).2 = 0) : valid (readHeader input).1 = true := by
  unfold readHeader at *
  split at success
  · contradiction
  · contradiction
  · split at success
    · simp_all
    · contradiction

end GoLean.Internal.Trace.Version

namespace GoLean.Debug.ELF

inductive CloseReply where
  | success
  | failure
  | panic
  deriving BEq

structure CloseStep where
  pending : Option (List CloseReply)
  reply : CloseReply
  called : Bool

/-- Go 1.27.0 debug/elf/file.go:266–273. Clearing happens after the
callback returns, even if it returns an error. A panic leaves it installed.
The list models a synthetic closer's successive responses. -/
def fileClose (pending : Option (List CloseReply)) : CloseStep :=
  match pending with
  | none => ⟨none, .success, false⟩
  | some (.panic :: remaining) => ⟨some remaining, .panic, true⟩
  | some (.failure :: _) => ⟨none, .failure, true⟩
  | some _ => ⟨none, .success, true⟩

structure FileSection where
  name : String
  kind : Nat

private def scan (accepts : FileSection → Bool) (index : Nat) :
    List (Option FileSection) → Except Unit (Option Nat)
  | [] => .ok none
  | none :: _ => .error ()
  | some current :: rest =>
    if accepts current then .ok (some index) else scan accepts (index + 1) rest

/-- Go 1.27.0 debug/elf/file.go:776–783. The index represents pointer identity. -/
def fileSection (sections : List (Option FileSection)) (name : String) : Except Unit (Option Nat) :=
  scan (·.name == name) 0 sections

/-- Go 1.27.0 debug/elf/file.go:277–284. The index represents pointer identity. -/
def fileSectionByType (sections : List (Option FileSection)) (kind : Nat) : Except Unit (Option Nat) :=
  scan (·.kind == kind) 0 sections

theorem fileClose_failure_clears (rest : List CloseReply) :
    fileClose (some (.failure :: rest)) = ⟨none, .failure, true⟩ := rfl
theorem fileClose_panic_preserves (rest : List CloseReply) :
    fileClose (some (.panic :: rest)) = ⟨some rest, .panic, true⟩ := rfl

theorem fileSection_keeps_first (headSection : FileSection) (rest : List (Option FileSection)) :
    fileSection (some headSection :: rest) headSection.name = .ok (some 0) := by
  simp [fileSection, scan]

theorem fileSectionByType_keeps_first (headSection : FileSection) (rest : List (Option FileSection)) :
    fileSectionByType (some headSection :: rest) headSection.kind = .ok (some 0) := by
  simp [fileSectionByType, scan]

end GoLean.Debug.ELF

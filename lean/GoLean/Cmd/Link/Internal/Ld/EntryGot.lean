import GoLean.Strconv.ParseIntegers

namespace GoLean.Cmd.Link.Internal.Ld.EntryGot

/-- Go 1.27.0 src/cmd/link/internal/ld/lib.go:3063–3073. Prefer a local ELF index when assigned. -/
def elfSymForReloc (globalIndex localIndex : Int) : Int :=
  if localIndex = 0 then globalIndex else localIndex

/-- Go 1.27.0 src/cmd/link/internal/ld/lib.go:2966–2985. Classify
numeric entry strings first, then consult symbol metadata. The first
result is the panic or diagnostic class. -/
def entryvalue (entry : List Nat) (kind : Nat) (value textAddress : Int) (aix : Bool) : Nat × Int :=
  match entry with
  | [] => (3, 0)
  | b :: _ =>
    if 48 ≤ b && b ≤ 57 then (0, (GoLean.Strconv.ParseIntegers.parseInt 64 entry 0 64).1)
    else match kind with
      | 0 => (1, 0)
      | 1 => (0, textAddress)
      | 2 => (0, value)
      | _ => (if aix then 0 else 2, value)

structure GOT where
  offset : Int
  length : Nat
  relSize : Nat
  addend : Nat
  info : Nat
  dynID : Nat
  dynCounter : Nat
  dynSize : Nat
  dynStringSize : Nat

/-- Go 1.27.0 src/cmd/link/internal/ld/lib.go:3074–3094 and elf.go
elfadddynsym. Model ELF32/64 slots and relocation metadata for an imported
symbol with a fixed external name and no imported-library annotation. -/
def addGotSym (wide : Bool) (slot : Int) (length relocationType dynID : Nat)
    (needsDynID : Bool) (counter : Nat) : GOT :=
  if slot ≥ 0 then ⟨slot, length, 0, 0, 0, dynID, counter, 0, 0⟩
  else
    let selected := if needsDynID then counter else dynID
    let size := if wide then 8 else 4
    let info := (selected <<< (if wide then 32 else 8)) ||| relocationType
    ⟨length, length+size, if wide then 24 else 8, length, info, selected,
      if needsDynID then counter+1 else counter,
      if needsDynID then (if wide then 24 else 16) else 0,
      if needsDynID then 15 else 0⟩

theorem elfSymForReloc_local (globalIndex localIndex : Int) (nonzero : localIndex ≠ 0) :
    elfSymForReloc globalIndex localIndex = localIndex := by simp [elfSymForReloc,nonzero]
theorem entryvalue_empty (kind : Nat) (value textAddress : Int) (aix : Bool) :
    entryvalue [] kind value textAddress aix = (3, 0) := rfl
theorem addGotSym_existing (wide : Bool) (slot : Int) (length relocationType dynID : Nat)
    (needsDynID : Bool) (counter : Nat) (existing : 0 ≤ slot) :
    (addGotSym wide slot length relocationType dynID needsDynID counter).length = length := by
  simp [addGotSym, existing]

end GoLean.Cmd.Link.Internal.Ld.EntryGot

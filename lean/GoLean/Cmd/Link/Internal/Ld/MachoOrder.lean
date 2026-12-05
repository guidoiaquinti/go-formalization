namespace GoLean.Cmd.Link.Internal.Ld.MachoOrder

structure Symbol where
  id : Nat
  name : String
  externalName : String
  kind : Nat
  reachable : Bool
  cgoStatic : Bool
  cgoDynamic : Bool
  isLocal : Bool
  hidden : Bool

private def unresolved (s : Symbol) : Bool := s.kind ≥ 4

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:889–897. Undefined
references take precedence over cgo export flags. -/
def symkind (s : Symbol) : Nat :=
  if unresolved s then 2 else if s.cgoStatic || s.cgoDynamic then 1 else 0

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:1048–1069. Export
eligible dynamically linked symbols, including special Go names. -/
def machoShouldExport (dynamic plugin : Bool) (s : Symbol) : Bool :=
  dynamic && !s.isLocal &&
    ((plugin && s.externalName.startsWith "plugin/fixture") ||
      s.name.startsWith "go:itab." ||
      (s.name.startsWith "type:" && !s.name.startsWith "type:.") ||
      s.name.startsWith "go:link.pkghash" || s.kind ≥ 2)

private def splits (all : List Symbol) : Nat → Nat → List Symbol
  | fuel+1, index =>
    match all.find? (fun s => s.name == s!"runtime.text.{index}") with
    | some s => s :: splits all fuel (index+1)
    | none => []
  | 0, _ => []

private def hasTextName (all : List Symbol) (name : String) : List Symbol :=
  all.filter (fun s => s.name == name && s.kind == 0)

private def rename (inode : Bool) (s : Symbol) : Symbol :=
  if inode && s.kind = 4 then {s with externalName := s.externalName ++ "$INODE64"} else s

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:899–1006. Collect
text, data and imports in source order, recording the represented macOS rename. -/
def collectmachosyms (all text : List Symbol) (strip dynamic inode : Bool) (sectionCount : Nat) :
    List Symbol :=
  let markers := if strip then [] else
    (if dynamic then [] else hasTextName all "runtime.text") ++
      splits all (sectionCount-1) 1 ++
      (if dynamic then [] else hasTextName all "runtime.etext")
  let text := text.filter (fun s => !strip || s.cgoDynamic)
  let rest := all.filter fun s => s.reachable &&
    (unresolved s || ((s.kind = 1 || s.kind = 2) && !s.hidden &&
      !s.name.isEmpty && !s.name.startsWith "." && (!strip || s.cgoDynamic)))
  markers ++ text ++ rest.map (rename inode)

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:1008–1028. Sort by
classification and then external name. The fixture has distinct keys
for distinct symbols and can contain repeated references to one symbol. -/
def machosymorder (all text : List Symbol) (strip dynamic inode : Bool) (sectionCount : Nat) :
    List Symbol :=
  (collectmachosyms all text strip dynamic inode sectionCount).mergeSort fun a b =>
    symkind a < symkind b || (symkind a == symkind b && a.externalName ≤ b.externalName)

theorem symkind_undefined (s : Symbol) (h : 4 ≤ s.kind) : symkind s = 2 := by
  simp [symkind, unresolved, h]
theorem machoShouldExport_local (dynamic plugin : Bool) (s : Symbol) (h : s.isLocal = true) :
    machoShouldExport dynamic plugin s = false := by simp [machoShouldExport, h]
private theorem splits_empty (fuel index : Nat) : splits [] fuel index = [] := by
  cases fuel <;> simp [splits]
theorem collectmachosyms_empty (strip dynamic inode : Bool) (sectionCount : Nat) :
    collectmachosyms [] [] strip dynamic inode sectionCount = [] := by
  cases strip <;> cases dynamic <;> simp [collectmachosyms, hasTextName, splits_empty]
theorem machosymorder_empty (strip dynamic inode : Bool) (sectionCount : Nat) :
    machosymorder [] [] strip dynamic inode sectionCount = [] := by
  simp [machosymorder, collectmachosyms_empty]

end GoLean.Cmd.Link.Internal.Ld.MachoOrder

namespace GoLean.Debug.ELF

/-- Go 1.27.0, src/debug/elf/file.go:1747–1850. Section selection and reads
are represented by their results; the model decodes the available bytes. -/
structure DynamicInput where
  wide : Bool
  little : Bool
  dynamic : Option (Except String (List Nat))
  strings : Except String (List Nat)

private def word (little : Bool) (bytes : List Nat) : Nat :=
  (if little then bytes.reverse else bytes).foldl (fun value byte => value * 256 + byte) 0

private def entries (width : Nat) (little : Bool) : Nat → List Nat → List (Nat × Nat)
  | 0, _ => []
  | n+1, bytes =>
    (word little (bytes.take width), word little ((bytes.drop width).take width)) ::
      entries width little n (bytes.drop (2 * width))

private def readDynamic (f : DynamicInput) : Except String (Option (List (Nat × Nat))) := do
  let some data := f.dynamic | return none
  let bytes ← data
  let width := if f.wide then 8 else 4
  if bytes.length % (2 * width) ≠ 0 then throw "entry-size"
  return some (entries width f.little (bytes.length / (2 * width)) bytes)

private def stringAt (bytes : List Nat) (offset : Nat) : Option String :=
  let suffix := bytes.drop offset
  if suffix.contains 0 then
    some (String.ofList ((suffix.takeWhile (· ≠ 0)).map Char.ofNat))
  else none

def fileDynValue (f : DynamicInput) (tag : Nat) : Except String (List Nat) := do
  let some table ← readDynamic f | return []
  return (table.filter (fun entry => entry.1 == tag)).map Prod.snd

def fileDynString (f : DynamicInput) (tag : Nat) : Except String (List String) := do
  if !([1, 14, 15, 29].contains tag) then throw "tag"
  let some table ← readDynamic f | return []
  let bytes ← f.strings
  return (table.filter (fun entry => entry.1 == tag)).filterMap (fun entry => stringAt bytes entry.2)

def fileImportedLibraries (f : DynamicInput) : Except String (List String) :=
  fileDynString f 1

theorem fileDynValue_absent (wide little : Bool) (table : Except String (List Nat)) (tag : Nat) :
    fileDynValue ⟨wide, little, none, table⟩ tag = .ok [] := rfl

theorem fileDynString_rejects_numeric (f : DynamicInput) :
    fileDynString f 5 = .error "tag" := rfl

theorem fileImportedLibraries_needed (f : DynamicInput) :
    fileImportedLibraries f = fileDynString f 1 := rfl

end GoLean.Debug.ELF

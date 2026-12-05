namespace GoLean.Debug.ELF.SymbolTables

structure Symbol where
  name : List Nat
  info : Nat
  other : Nat
  sectionIndex : Nat
  value : Nat
  size : Nat

private def word (little : Bool) (atByte width : Nat) (bytes : List Nat) : Nat :=
  let word := (bytes.drop atByte).take width
  (if little then word.reverse else word).foldl (fun value b => value*256+b) 0

private def readSymbol (wide little : Bool) (strings bytes : List Nat) : Symbol :=
  let name := (strings.drop (word little 0 4 bytes)).takeWhile (· != 0)
  if wide then
    ⟨name, bytes[4]!, bytes[5]!, word little 6 2 bytes, word little 8 8 bytes, word little 16 8 bytes⟩
  else
    ⟨name, bytes[12]!, bytes[13]!, word little 14 2 bytes, word little 4 4 bytes, word little 8 4 bytes⟩

private def readRecords (wide little : Bool) (strings : List Nat) (stride : Nat) :
    Nat → List Nat → List Symbol
  | fuel+1, bytes =>
    readSymbol wide little strings (bytes.take stride) ::
      readRecords wide little strings stride fuel (bytes.drop stride)
  | 0, _ => []

/-- Go 1.27.0 src/debug/elf/file.go:660–761. Decode bounded symbol
sections and omit their first null record. The linked string table is valid. -/
def readTable (wide little : Bool) (table : Option (List Nat)) (strings : List Nat) :
    Except String (List Symbol) := do
  let some bytes := table | throw "no-symbols"
  if bytes.isEmpty then throw "no-symbols"
  let stride := if wide then 24 else 16
  if bytes.length % stride != 0 then throw "entry-size"
  return readRecords wide little strings stride (bytes.length/stride-1) (bytes.drop stride)

/-- Go 1.27.0 src/debug/elf/file.go:1389–1392. Read the static symbol table. -/
def symbols (wide little : Bool) (table : Option (List Nat)) (strings : List Nat) :
    Except String (List Symbol) :=
  readTable wide little table strings

/-- Go 1.27.0 src/debug/elf/file.go:1403–1417. Read the dynamic symbol table
in files without GNU version sections. -/
def dynamicSymbols (wide little : Bool) (table : Option (List Nat)) (strings : List Nat) :
    Except String (List Symbol) :=
  readTable wide little table strings

theorem symbols_missing (wide little : Bool) (strings : List Nat) :
    symbols wide little none strings = .error "no-symbols" := rfl

theorem dynamicSymbols_missing (wide little : Bool) (strings : List Nat) :
    dynamicSymbols wide little none strings = .error "no-symbols" := rfl

end GoLean.Debug.ELF.SymbolTables

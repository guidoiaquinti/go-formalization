namespace GoLean.Cmd.Link.Internal.Ld.MachoTables

structure Symbol where
  name : String
  address : Nat
  sectionIndex : Nat
  undefined : Bool
  exported : Bool
  cgoStatic : Bool
  cgoDynamic : Bool

private def word (width value : Nat) : List Nat :=
  (List.range width).map (fun i => (value / 256^i) % 256)

private def emit (ptrWidth : Nat) (current : List Nat × List Nat) (s : Symbol) :
    List Nat × List Nat :=
  let (table, strings) := current
  let name := "_" ++ s.name.replace "·" "."
  let strings' := strings ++ name.toUTF8.data.toList.map UInt8.toNat ++ [0]
  let index := word 4 strings.length
  let record := if s.undefined then [1,0,0,0] ++ List.replicate ptrWidth 0 else
    let flags := if s.exported || s.cgoDynamic then 15 else if s.cgoStatic then 31 else 14
    [flags, s.sectionIndex % 256, 0, 0] ++ word ptrWidth s.address
  (table ++ index ++ record, strings')

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:1071–1121. Emit
bounded little-endian nlist and name records in input order. The
symbols carry the section and visibility selected by the linker. -/
def machosymtab (ptrWidth : Nat) (symbols : List Symbol) : List Nat × List Nat :=
  symbols.foldl (emit ptrWidth) ([], [])

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:1123–1159. Emit load
command fields for the three ranges and indirect symbol table. -/
def machodysymtab (locals exports imports base symtabSize pltSize gotSize : Nat) : List Nat :=
  [0, locals, locals, exports, locals+exports, imports, 0,0,0,0,0,0,
    (base+symtabSize) % 2^32, ((pltSize+gotSize)/4) % 2^32, 0,0,0,0]

theorem machosymtab_empty (ptrWidth : Nat) : machosymtab ptrWidth [] = ([], []) := rfl
theorem machodysymtab_length (locals exports imports base symtabSize pltSize gotSize : Nat) :
    (machodysymtab locals exports imports base symtabSize pltSize gotSize).length = 18 := rfl

end GoLean.Cmd.Link.Internal.Ld.MachoTables

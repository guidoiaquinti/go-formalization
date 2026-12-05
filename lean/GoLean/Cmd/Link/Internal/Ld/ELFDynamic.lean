namespace GoLean.Cmd.Link.Internal.Ld.ELFDynamic

private def word (little : Bool) (width value : Nat) : List Nat :=
  let bytes := (List.range width).map (fun i => (value / 256^i) % 256)
  if little then bytes else bytes.reverse

private def width (wide : Bool) : Nat := if wide then 8 else 4

/-- Go 1.27.0 src/cmd/link/internal/ld/elf.go:562–570. Append a tag
and value in target byte order at the selected ELF word width. -/
def elfWriteDynent (data : List Nat) (wide little : Bool) (tag value : Nat) : List Nat :=
  data ++ word little (width wide) tag ++ word little (width wide) value

structure Relocation where
  offset : Nat
  size : Nat
  addend : Int

/-- Go 1.27.0 src/cmd/link/internal/ld/elf.go:572–579. The second word
is a zero-filled address slot with a relocation to the supplied symbol. -/
def elfWriteDynentSymPlus (data : List Nat) (wide little : Bool) (tag : Nat) (add : Int) :
    List Nat × Relocation :=
  (elfWriteDynent data wide little tag 0, ⟨data.length+width wide, width wide, add⟩)

structure DynamicResult where
  dynID : Int
  counter : Nat
  errorCount : Nat
  symbol : List Nat
  strings : List Nat
  entries : List Nat
  relocation : Option Relocation

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 src/cmd/link/internal/ld/go.go:364–378 and elf.go
elfadddynsym. Model dispatch, an ELF import or exported text symbol,
and one representative optional library name. -/
def addDynsym (wide little : Bool) (target : Nat) (external : Bool) (dynID : Int)
    (counter size kind : Nat) (library seen : Bool) : DynamicResult :=
  if dynID ≥ 0 || external then ⟨dynID, counter, 0, [], [], [], none⟩
  else if target != 0 then ⟨dynID, counter, if target = 2 then 0 else 1, [], [], [], none⟩
  else
    let text := kind != 0
    let name := ascii "fixture.symbol" ++ [0]
    let info := if text && (wide || little) then 18 else 17
    let shndx := if text then 1 else 0
    let tail := [info, 0] ++ word little 2 shndx
    let symbol := if wide then ([0,0,0,0] ++ tail ++ List.replicate 8 0 ++ word little 8 size)
      else ([0,0,0,0] ++ List.replicate 4 0 ++ word little 4 size ++ tail)
    let addLibrary := wide && library && kind != 2 && !seen
    let strings := if addLibrary then name ++ ascii "libfixture.so" ++ [0] else name
    let entries := if addLibrary then elfWriteDynent [] wide little 1 name.length else []
    let reloc := if text then some ⟨if wide then 8 else 4, width wide, 0⟩ else none
    ⟨counter, counter+1, 0, symbol, strings, entries, reloc⟩

theorem elfWriteDynent_size (data : List Nat) (wide little : Bool) (tag value : Nat) :
    (elfWriteDynent data wide little tag value).length = data.length + 2 * width wide := by
  cases wide <;> cases little <;> simp [elfWriteDynent, width, word]

theorem elfWriteDynentSymPlus_addend (data : List Nat) (wide little : Bool) (tag : Nat) (add : Int) :
    (elfWriteDynentSymPlus data wide little tag add).2.addend = add := rfl

theorem addDynsym_external (wide little : Bool) (target : Nat) (dynID : Int)
    (counter size kind : Nat) (library seen : Bool) :
    (addDynsym wide little target true dynID counter size kind library seen).dynID = dynID := by
  simp [addDynsym]

end GoLean.Cmd.Link.Internal.Ld.ELFDynamic

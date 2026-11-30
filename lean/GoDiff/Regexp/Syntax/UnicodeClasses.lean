import GoDiff.Regexp.Syntax.UnicodeCatalog
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax
open GoLean.Regexp.Syntax.UnicodeClasses

private def asString (bytes : Bytes) : String :=
  String.fromUTF8! ⟨(bytes.map UInt8.ofNat).toArray⟩

private def nums (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def tables (input : Option Table) : String :=
  match input with
  | none => "-"
  | some [] => "_"
  | some table => nums (table.flatMap (fun row => [row.lo,row.hi,row.stride]))

private def showSelection : Option Selection → String
  | none => "0;-;-"
  | some selection =>
    let sign : Int := if selection.negative then -1 else 1
    s!"{sign};{tables (some selection.pair.base)};{tables selection.pair.fold}"

private def ranges (input : List RuneRange) : String :=
  nums (input.flatMap fun (lo,hi) => [lo,hi])

private def showExpanded : Except Issue (Option Expanded) → String
  | .error (kind, expr) => s!"error:{kind}:{nums expr}"
  | .ok none => "-"
  | .ok (some out) => s!"{ranges out.destination.visible};{ranges out.scratch};{nums out.rest}"

private def aliasText (aliases : List (Bytes × Bytes)) : String :=
  String.intercalate "," <|
    ((aliases.map (fun (key,value) => asString key ++ "=" ++ asString value)).mergeSort)

def main (args : List String) : IO Unit := do
  let [registry] := args | throw (IO.userError "expected Unicode registry path")
  let catalog ← GoDiff.Regexp.Syntax.UnicodeCatalog.load registry
  let aliases := initAliases catalog
  runTuple fun row => do
    if row == [0] then return aliasText aliases.categories ++ "|" ++ aliasText aliases.scripts
    let _ :: flags :: nameLength :: bytes := row.map Int.toNat
      | throw (IO.userError "expected Unicode class row")
    let name := bytes.take nameLength
    let input := bytes.drop nameLength
    let dst : ClassStore := ⟨[(1,3),(257,259)], [(1,3),(257,259)], true⟩
    let scratch := [(90,92)]
    return showSelection (unicodeTable catalog aliases name) ++ "|" ++
      showExpanded (parseUnicodeClass catalog aliases input dst scratch (flags.testBit 0) (flags.testBit 1))

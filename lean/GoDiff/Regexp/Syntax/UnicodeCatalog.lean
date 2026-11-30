import GoLean.Regexp.Syntax.UnicodeClasses

namespace GoDiff.Regexp.Syntax.UnicodeCatalog

open GoLean.Regexp.Syntax.UnicodeClasses

private def asBytes (text : String) : Bytes := text.toUTF8.data.toList.map UInt8.toNat

private def rows : List Nat → Table
  | lo :: hi :: stride :: rest => ⟨lo, hi, stride⟩ :: rows rest
  | _ => []

private def decodeRows (raw : String) : Option Table := do
  if raw == "-" then none
  else if raw == "_" then some []
  else rows <$> (raw.splitOn ",").mapM String.toNat?

def load (path : String) : IO Catalog := do
  let data ← IO.FS.readFile path
  let mut catalog : Catalog := ⟨[], [], []⟩
  for row in data.splitOn "\n" do
    match row.splitOn " " with
    | ["A", source, actual] =>
      catalog := { catalog with categoryAliases := (asBytes source, asBytes actual) :: catalog.categoryAliases }
    | [tag, name, base, fold] =>
      let some rangeTable := decodeRows base | throw (IO.userError "invalid range table")
      let entry := (asBytes name, ⟨rangeTable, decodeRows fold⟩)
      if tag == "C" then catalog := { catalog with categories := entry :: catalog.categories }
      else if tag == "S" then catalog := { catalog with scripts := entry :: catalog.scripts }
      else throw (IO.userError "invalid range table tag")
    | [""] => pure ()
    | _ => throw (IO.userError "invalid range registry row")
  return catalog

end GoDiff.Regexp.Syntax.UnicodeCatalog

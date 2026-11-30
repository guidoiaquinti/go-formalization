import GoLean.Regexp.Syntax.CanonicalName
import GoLean.Regexp.Syntax.ClassExpansion
import GoLean.Regexp.Syntax.LexicalHelpers

namespace GoLean.Regexp.Syntax.UnicodeClasses

open ClassExpansion (Row appendTable appendNegatedTable cleanClass)

abbrev Bytes := List Nat

abbrev Table := List Row

structure Pair where
  base : Table
  fold : Option Table

structure Catalog where
  categories : List (Bytes × Pair)
  scripts : List (Bytes × Pair)
  categoryAliases : List (Bytes × Bytes)

structure Aliases where
  categories : List (Bytes × Bytes)
  scripts : List (Bytes × Bytes)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

def initAliases (catalog : Catalog) : Aliases :=
  ⟨catalog.categoryAliases.map (fun (key, value) => (canonicalName key, value)),
    catalog.scripts.map (fun (key, _) => (canonicalName key, key))⟩

structure Selection where
  pair : Pair
  negative : Bool

private def lookup (values : List (Bytes × α)) (name : Bytes) : Option α :=
  (values.find? (fun entry => entry.1 == name)).map Prod.snd

/-- Go 1.27.0 regexp/syntax/parse.go:1720. The catalog contains the pinned
Unicode category, script and fold tables. -/
def unicodeTable (catalog : Catalog) (aliases : Aliases) (name : Bytes) : Option Selection :=
  let key := canonicalName name
  let any : Table := [⟨0,0xffff,1⟩, ⟨0x10000,0x10ffff,1⟩]
  let asciiRange : Table := [⟨0,127,1⟩]
  match key with
  | [65,110,121] => some ⟨⟨any, some any⟩, false⟩
  | [65,115,115,105,103,110,101,100] =>
    (lookup catalog.categories (ascii "Cn")).map (fun p => ⟨⟨p.base, some p.base⟩, true⟩)
  | [65,115,99,105,105] =>
    some ⟨⟨asciiRange, some (asciiRange ++ [⟨0x17f,0x17f,1⟩, ⟨0x212a,0x212a,1⟩])⟩, false⟩
  | [76,99] => (lookup catalog.categories (ascii "LC")).map (fun p => ⟨p, false⟩)
  | _ =>
    let concrete := lookup catalog.categories key
      <|> lookup catalog.scripts key
    let resolved := concrete <|> ((lookup aliases.categories key).bind (lookup catalog.categories))
      <|> ((lookup aliases.scripts key).bind (lookup catalog.scripts))
    resolved.map (fun p => ⟨p, false⟩)

abbrev Issue := String × Bytes

private def group (s : Bytes) : Except Issue (Bytes × Bytes × Bytes) := do
  let (c, rest) ← (nextRune (s.drop 2)).mapError (fun suffix => ("invalid UTF-8", suffix))
  if c != 123 then
    let seq := s.take (s.length - rest.length)
    pure (seq, seq.drop 2, rest)
  else
    match rest.idxOf? 125 with
    | none =>
      match checkUTF8 s with
      | some suffix => throw ("invalid UTF-8", suffix)
      | none => throw ("invalid character class range", s)
    | some i =>
      let name := rest.take i
      match checkUTF8 name with
      | some suffix => throw ("invalid UTF-8", suffix)
      | none => pure (s.take (4+i), name, rest.drop (i+1))

structure Expanded where
  destination : ClassStore
  scratch : List RuneRange
  rest : Bytes

/-- Go 1.27.0 regexp/syntax/parse.go:1760. Models projected slices and
the old scratch section retained past the merged length. -/
def parseUnicodeClass (catalog : Catalog) (aliases : Aliases) (s : Bytes)
    (dst : ClassStore) (scratch : List RuneRange) (fold enabled : Bool) :
    Except Issue (Option Expanded) := do
  let 92 :: lead :: _ := s | return none
  if !enabled || ![112,80].contains lead then return none
  let (seq, name, rest) ← group s
  let negate := name.head? == some 94
  let key := if negate then name.drop 1 else name
  let some result := unicodeTable catalog aliases key
    | throw ("invalid character class range", seq)
  let negative := ((lead == 80) != negate) != result.negative
  let pair := result.pair
  let output (store : ClassStore) (work : List RuneRange) :=
    some ⟨store, work, rest⟩
  if fold then
    if let some extra := pair.fold then
      let buffer := appendTable (appendTable ⟨[], scratch, true⟩ pair.base) extra
      let (merged, work) := cleanClass buffer.visible
      return output (if negative then appendNegatedClass dst merged else appendClass dst merged) work
  return output (if negative then appendNegatedTable dst pair.base else appendTable dst pair.base) scratch

theorem initAliases_categories (c : Catalog) :
    (initAliases c).categories = c.categoryAliases.map (fun (key, value) => (canonicalName key, value)) := rfl

theorem unicodeTable_any (c : Catalog) (a : Aliases) :
    (unicodeTable c a [65,110,121]).map Selection.negative = some false := rfl

theorem parseUnicodeClass_empty (c : Catalog) (a : Aliases) (s : ClassStore)
    (scratch : List RuneRange) (fold enabled : Bool) :
    parseUnicodeClass c a [] s scratch fold enabled = .ok none := rfl

end GoLean.Regexp.Syntax.UnicodeClasses

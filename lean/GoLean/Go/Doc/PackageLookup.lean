namespace GoLean.Go.Doc

abbrev RawName := List UInt8

structure LookupPackageState where
  name : RawName
  imports : List (RawName × RawName)
  symbols : List (RawName × Bool)

private def lookupEntry (key : RawName) (table : List (RawName × α)) : Option α :=
  (table.find? fun entry => entry.1 == key).map Prod.snd

/-- Go 1.27.0, src/go/doc/doc.go:330–342.
An absent receiver represents a panic. An empty present import marks ambiguity. -/
def lookupPackage (receiver : Option LookupPackageState) (name : RawName) :
    Option (RawName × Bool) :=
  receiver.map fun state =>
    match lookupEntry name state.imports with
    | some path => (path, !path.isEmpty)
    | none => ([], state.name == name)

/-- Go 1.27.0, src/go/doc/doc.go:316–321. The method key uses exactly one
inserted dot, while top-level names are used verbatim. -/
def lookupSym (receiver : Option LookupPackageState) (recv name : RawName) : Option Bool :=
  receiver.map fun state =>
    let key := if recv.isEmpty then name else recv ++ [46] ++ name
    (lookupEntry key state.symbols).getD false

theorem lookupPackage_nil (name : RawName) : lookupPackage none name = none := rfl

theorem lookupPackage_import (state : LookupPackageState) (name path : RawName)
    (found : lookupEntry name state.imports = some path) :
    lookupPackage (some state) name = some (path, !path.isEmpty) := by
  simp [lookupPackage, found]

theorem lookupPackage_ambiguous (state : LookupPackageState) (name : RawName)
    (ambiguous : lookupEntry name state.imports = some []) :
    lookupPackage (some state) name = some ([], false) :=
  lookupPackage_import state name [] ambiguous

theorem lookupPackage_selfOrMiss (state : LookupPackageState) (name : RawName)
    (missing : lookupEntry name state.imports = none) :
    lookupPackage (some state) name = some ([], state.name == name) := by
  simp [lookupPackage, missing]

theorem lookupSym_nil (recv name : RawName) : lookupSym none recv name = none := rfl

theorem lookupSym_top (state : LookupPackageState) (name : RawName) :
    lookupSym (some state) [] name = some ((lookupEntry name state.symbols).getD false) :=
  rfl

theorem lookupSym_method (state : LookupPackageState) (first : UInt8) (rest name : RawName) :
    lookupSym (some state) (first :: rest) name =
      some ((lookupEntry ((first :: rest) ++ [46] ++ name) state.symbols).getD false) :=
  rfl

theorem lookupSym_dottedCollision (state : LookupPackageState) (first : UInt8)
    (rest name : RawName) :
    lookupSym (some state) (first :: rest) name =
      lookupSym (some state) [] ((first :: rest) ++ [46] ++ name) := rfl

end GoLean.Go.Doc

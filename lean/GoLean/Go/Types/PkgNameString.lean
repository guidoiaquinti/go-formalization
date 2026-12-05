import GoLean.Strconv.QuoteString

namespace GoLean.Go.Types.PkgNameString

abbrev Bytes := List Nat

structure PkgName where
  name : Bytes
  importedPath : Option Bytes
  containingPath : Option Bytes
  importedName : Bytes

def prefixBytes : Bytes := [112, 97, 99, 107, 97, 103, 101, 32]

/-- Go 1.27.0, go/types/object.go:520–531 and 641–648.
Use the local name, optionally followed by the quoted imported path.
A missing receiver or imported package gives a runtime panic. -/
def pkgNameString : Option PkgName → Except Unit Bytes
  | none => .error ()
  | some obj =>
    match obj.importedPath with
    | none => .error ()
    | some path =>
      let base := prefixBytes ++ obj.name
      if path.isEmpty || path == obj.name then .ok base
      else .ok (base ++ [32, 40] ++ GoLean.Strconv.QuoteString.quote path ++ [41])

theorem absent_receiver : pkgNameString none = .error () := rfl

theorem absent_import (name importedName : Bytes) (owner : Option Bytes) :
    pkgNameString (some ⟨name, none, owner, importedName⟩) = .error () := rfl

theorem empty_path (name importedName : Bytes) (owner : Option Bytes) :
    pkgNameString (some ⟨name, some [], owner, importedName⟩) =
      .ok ([112, 97, 99, 107, 97, 103, 101, 32] ++ name) := rfl

theorem matching_path (name importedName : Bytes) (owner : Option Bytes) :
    pkgNameString (some ⟨name, some name, owner, importedName⟩) = .ok (prefixBytes ++ name) := by
  simp [pkgNameString]

theorem different_path (name path importedName : Bytes) (owner : Option Bytes)
    (nonempty : path ≠ []) (different : path ≠ name) :
    pkgNameString (some ⟨name, some path, owner, importedName⟩) =
      .ok ([112, 97, 99, 107, 97, 103, 101, 32] ++ name ++ [32, 40] ++
        GoLean.Strconv.QuoteString.quote path ++ [41]) := by
  simp [pkgNameString, prefixBytes, nonempty, different]

theorem ignores_other_package_metadata (name : Bytes) (path owner1 owner2 : Option Bytes)
    (importedName1 importedName2 : Bytes) :
    pkgNameString (some ⟨name, path, owner1, importedName1⟩) =
      pkgNameString (some ⟨name, path, owner2, importedName2⟩) := by
  cases path <;> rfl

end GoLean.Go.Types.PkgNameString

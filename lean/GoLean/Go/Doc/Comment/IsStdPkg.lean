import GoLean.Go.Doc.Comment.DefaultLookupPackage

namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0, src/go/doc/comment/parse.go:262–265.
Search the pinned table by raw byte order and retain only the found bit. -/
def isStdPkg (name : List (BitVec 8)) : Bool :=
  let index := GoLean.Sort.searchInterval
    (fun i => GoLean.Strings.compare stdPackagePaths[i]! name != -1) 0 stdPackagePaths.size
  match stdPackagePaths[index]? with
  | none => false
  | some candidate => decide (candidate = name)

private theorem isStdPkg_lookup (name : List (BitVec 8)) :
    isStdPkg name = (defaultLookupPackage name).isSome := by
  simp only [isStdPkg, defaultLookupPackage]
  split
  · rename_i result miss
    simp [miss]
  · rename_i result candidate hit
    by_cases same : candidate = name <;> simp [hit, same]

theorem isStdPkg_spec (name : List (BitVec 8)) :
    isStdPkg name = true ↔ name ∈ stdPackagePaths.toList := by
  rw [isStdPkg_lookup]
  by_cases member : name ∈ stdPackagePaths.toList
  · simp [defaultLookupPackage_hit name member, member]
  · simp [defaultLookupPackage_miss name member, member]

theorem isStdPkg_slash (name : List (BitVec 8)) (slash : 47 ∈ name) :
    isStdPkg name = false := by
  rw [isStdPkg_lookup, defaultLookupPackage_slash name slash]
  rfl

end GoLean.Go.Doc.Comment

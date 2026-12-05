import GoLean.Go.Doc.Comment.Identifier
import GoLean.Go.Doc.Comment.DefaultLookupPackage

namespace GoLean.Go.Doc.Comment

abbrev DocNameBytes := List (BitVec 8)

private def afterLastDot (text : DocNameBytes) : Nat :=
  text.length - (text.reverse.takeWhile fun byte => byte != 46#8).length

/-- Go 1.27.0, src/go/doc/comment/parse.go:878–888. The success flag is
true for a valid bare name as well as a valid last-dot suffix. -/
def splitDocName (text : DocNameBytes) : DocNameBytes × DocNameBytes × Bool :=
  let pos := afterLastDot text
  let name := text.drop pos
  if isName name then (text.take (pos - 1), name, true) else (text, [], false)

theorem splitDocName_valid (text : DocNameBytes)
    (valid : isName (text.drop (afterLastDot text)) = true) :
    splitDocName text =
      (text.take (afterLastDot text - 1), text.drop (afterLastDot text), true) := by
  simp [splitDocName, valid]

theorem splitDocName_invalid (text : DocNameBytes)
    (invalid : isName (text.drop (afterLastDot text)) = false) :
    splitDocName text = (text, [], false) := by
  simp [splitDocName, invalid]

theorem splitDocName_bare (text : DocNameBytes) (noDot : 46#8 ∉ text)
    (valid : isName text = true) : splitDocName text = ([], text, true) := by
  have keep (xs : DocNameBytes) (absent : 46#8 ∉ xs) :
      xs.takeWhile (fun byte => byte != 46#8) = xs := by
    induction xs with
    | nil => rfl
    | cons x xs ih =>
      have absent' : x ≠ 46#8 ∧ 46#8 ∉ xs := by
        simpa [eq_comm] using absent
      have differs : (x != 46#8) = true := bne_iff_ne.mpr absent'.1
      simp [List.takeWhile, differs, ih absent'.2]
  have cut : afterLastDot text = 0 := by
    have absent : 46#8 ∉ text.reverse := by simp [noDot]
    simp [afterLastDot, keep text.reverse absent]
  simp [splitDocName, cut, valid]

abbrev LookupPkgCallback := DocNameBytes → Except Unit (Option DocNameBytes)

/-- A missing parser represents either a nil parseDoc receiver or a nil
embedded parser. A callback hit can return an empty path. A callback panic
is distinct from a miss. -/
abbrev LookupPkgParser := Option (Option LookupPkgCallback)

/-- Go 1.27.0, src/go/doc/comment/parse.go:246–260. A slash bypasses
both receiver access and callbacks. The second projection records whether
the callback ran, including on panic. -/
def lookupPkg (validImportPath : DocNameBytes → Bool) (parser : LookupPkgParser)
    (name : DocNameBytes) : Except Unit (Option DocNameBytes) × Bool :=
  if 47#8 ∈ name then
    (.ok (if validImportPath name then some name else none), false)
  else
    match parser with
    | none => (.error (), false)
    | some none => (.ok (defaultLookupPackage name), false)
    | some (some callback) =>
      match callback name with
      | .error () => (.error (), true)
      | .ok (some path) => (.ok (some path), true)
      | .ok none => (.ok (defaultLookupPackage name), true)

theorem lookupPkg_slash (valid : DocNameBytes → Bool) (parser : LookupPkgParser)
    (name : DocNameBytes) (slash : 47#8 ∈ name) :
    lookupPkg valid parser name = (.ok (if valid name then some name else none), false) := by
  simp [lookupPkg, slash]

theorem lookupPkg_nil (valid : DocNameBytes → Bool) (name : DocNameBytes)
    (noSlash : 47#8 ∉ name) :
    lookupPkg valid none name = (.error (), false) := by
  simp [lookupPkg, noSlash]

theorem lookupPkg_callback (valid : DocNameBytes → Bool) (callback : LookupPkgCallback)
    (name : DocNameBytes) (noSlash : 47#8 ∉ name) :
    lookupPkg valid (some (some callback)) name =
      (match callback name with
       | .error () => .error ()
       | .ok (some path) => .ok (some path)
       | .ok none => .ok (defaultLookupPackage name), true) := by
  simp [lookupPkg, noSlash]
  cases callback name with
  | error thrown => cases thrown; rfl
  | ok result => cases result <;> rfl

theorem lookupPkg_default (valid : DocNameBytes → Bool) (name : DocNameBytes)
    (noSlash : 47#8 ∉ name) :
    lookupPkg valid (some none) name = (.ok (defaultLookupPackage name), false) := by
  simp [lookupPkg, noSlash]

end GoLean.Go.Doc.Comment

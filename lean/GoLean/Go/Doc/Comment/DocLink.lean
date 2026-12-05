import GoLean.Go.Doc.Comment.DocNames
import GoLean.Go.Doc.Comment.ImportPath
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeLastRuneInString
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc.Comment

structure DocLinkTarget where
  importPath : DocNameBytes
  receiver : DocNameBytes
  name : DocNameBytes

structure DocLinkLookups where
  packages : LookupPkgParser
  symbols : Option (DocNameBytes → DocNameBytes → Except Unit Bool)

inductive DocLinkCall where
  | package (name : DocNameBytes)
  | symbol (receiver name : DocNameBytes)

abbrev DocLinkResult := Except Unit (Option DocLinkTarget) × Option DocLinkCall

private def boundaryRune (r : Nat) : Bool :=
  GoLean.Unicode.Classification.isPunct (Int.ofNat r) || r == 32 || r == 9 || r == 10

private def stripStar : DocNameBytes → DocNameBytes
  | [] => []
  | b :: rest => if b == 42#8 then rest else b :: rest

private def packageTarget (width : Nat) (lookups : DocLinkLookups)
    (pkg recv name : DocNameBytes) : DocLinkResult :=
  let (path, called) := lookupPkg (validImportPath width) lookups.packages pkg
  (path.map (Option.map (fun path => ⟨path, recv, name⟩)),
    if called then some (.package pkg) else none)

private def symbolTarget (lookups : DocLinkLookups) (recv name : DocNameBytes) : DocLinkResult :=
  match lookups.symbols with
  | none => (.error (), none)
  | some lookup => ((lookup recv name).map (fun found =>
      if found then some ⟨[], recv, name⟩ else none), some (.symbol recv name))

/-- Go 1.27.0, src/go/doc/comment/parse.go:839–873. The output projects a
    successful fresh link to its fields and records the invoked lookup,
    including calls that panic. Link text is still unset at this stage. -/
def docLink (width : Nat) (lookups : DocLinkLookups)
    (text before after : DocNameBytes) : DocLinkResult :=
  if !before.isEmpty && !boundaryRune (GoLean.Unicode.Utf8.decodeLastRuneInString
      (before.map BitVec.toNat)).1 then (.ok none, none)
  else if !after.isEmpty && !boundaryRune (GoLean.Unicode.Utf8.decodeRuneInString
      (after.map BitVec.toNat)).1 then (.ok none, none)
  else
    let (pkg, name, found) := splitDocName (stripStar text)
    let (pkg, recv) := if found then
      let (pkg, recv, _) := splitDocName pkg
      (pkg, recv)
    else (pkg, [])
    if pkg.isEmpty then symbolTarget lookups recv name
    else packageTarget width lookups pkg recv name

private def acceptedBoundaries (before after : DocNameBytes) : Prop :=
  (before = [] ∨ boundaryRune (GoLean.Unicode.Utf8.decodeLastRuneInString
      (before.map BitVec.toNat)).1 = true) ∧
  (after = [] ∨ boundaryRune (GoLean.Unicode.Utf8.decodeRuneInString
      (after.map BitVec.toNat)).1 = true)

private theorem invalidBoundary (context : DocNameBytes) (valid : Bool) :
    (!context.isEmpty && !valid) = true ↔ ¬ (context = [] ∨ valid = true) := by
  cases context <;> cases valid <;> simp

theorem docLink_rejectsBoundary (width : Nat) (lookups : DocLinkLookups)
    (text before after : DocNameBytes) (invalid : ¬ acceptedBoundaries before after) :
    docLink width lookups text before after = (.ok none, none) := by
  by_cases left : before = [] ∨ boundaryRune (GoLean.Unicode.Utf8.decodeLastRuneInString
      (before.map BitVec.toNat)).1 = true
  · have right : ¬ (after = [] ∨ boundaryRune (GoLean.Unicode.Utf8.decodeRuneInString
        (after.map BitVec.toNat)).1 = true) := fun h => invalid ⟨left, h⟩
    simp only [docLink, invalidBoundary, left, right, not_true_eq_false, not_false_eq_true, ite_false, ite_true]
  · simp only [docLink, invalidBoundary, left, not_false_eq_true, ite_true]

theorem docLink_routes (width : Nat) (lookups : DocLinkLookups)
    (text before after stem suffix pkg recv : DocNameBytes) (found : Bool)
    (bounds : acceptedBoundaries before after)
    (primary : splitDocName (stripStar text) = (stem, suffix, found))
    (qualified : (if found then
      let (base, receiver, _) := splitDocName stem
      (base, receiver)
      else (stem, [])) = (pkg, recv)) :
    docLink width lookups text before after =
      if pkg = [] then
        match lookups.symbols with
        | none => (.error (), none)
        | some lookup =>
          ((lookup recv suffix).map (fun allowed => if allowed then
            some ⟨[], recv, suffix⟩ else none), some (.symbol recv suffix))
      else
        let (resolved, called) := lookupPkg (validImportPath width) lookups.packages pkg
        (resolved.map (Option.map (fun path => ⟨path, recv, suffix⟩)),
          if called then some (.package pkg) else none) := by
  rcases bounds with ⟨left, right⟩
  simp only [docLink, invalidBoundary, left, right, not_true_eq_false, ite_false, primary,
    qualified, List.isEmpty_iff, symbolTarget, packageTarget]

end GoLean.Go.Doc.Comment

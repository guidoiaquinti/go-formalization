namespace GoLean.Go.Doc

structure FileExportsResult where
  panicked : Bool
  length : Nat
  backing : Option (List Nat)
  deriving DecidableEq

private def collectDecls (filter : Nat → Option Bool) : List Nat → Bool × List Nat
  | [] => (false, [])
  | decl :: tail =>
    match filter decl with
    | none => (true, [])
    | some keep =>
      let (failed, retained) := collectDecls filter tail
      (failed, if keep then decl :: retained else retained)

/-- Go 1.27.0, src/go/doc/exports.go:315–324. Each declaration is
    passed to the delegate in source order. Retained identities are
    written into the front of the same backing, and the header is
    shortened only if the traversal finishes. The delegate projects
    each observable keep/drop/panic result, excluding its own mutations. -/
def fileExports (backing : Option (List Nat)) (length : Nat)
    (filter : Nat → Option Bool) : FileExportsResult :=
  let (failed, written) := collectDecls filter ((backing.getD []).take length)
  ⟨failed, if failed then length else written.length,
    backing.map fun slots => written ++ slots.drop written.length⟩

private theorem collectDecls_spec (filter : Nat → Option Bool) (decls : List Nat) :
    collectDecls filter decls =
      (decls.any (fun id => (filter id).isNone),
        (decls.takeWhile (fun id => (filter id).isSome)).filter (fun id => filter id == some true)) := by
  induction decls with
  | nil => rfl
  | cons id rest ih =>
    cases result : filter id with
    | none => simp [collectDecls, result]
    | some keep => cases keep <;> simp [collectDecls, result, ih]

/-- The output is a stable subsequence. On a delegate panic, only writes
    for earlier accepted declarations persist and the old length survives. -/
theorem fileExports_spec (backing : Option (List Nat)) (length : Nat)
    (filter : Nat → Option Bool) :
    let visible := (backing.getD []).take length
    let completed := visible.takeWhile fun id => (filter id).isSome
    let accepted := completed.filter fun id => filter id == some true
    let failed := visible.any fun id => (filter id).isNone
    fileExports backing length filter =
      ⟨failed, if failed then length else accepted.length,
        backing.map fun old => accepted ++ old.drop accepted.length⟩ := by
  simp [fileExports, collectDecls_spec]

theorem fileExports_nil (filter : Nat → Option Bool) :
    fileExports none 0 filter = ⟨false, 0, none⟩ := rfl

end GoLean.Go.Doc

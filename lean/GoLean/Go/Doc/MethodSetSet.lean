import GoLean.Go.Doc.RecvString

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

structure MethodEntry where
  doc : Bytes
  name : Bytes
  decl : Nat
  recv : Bytes
  orig : Bytes
  level : Int

abbrev MethodEntries := Bytes → Option (Option MethodEntry)

inductive MethodReceiver where
  | absent
  | fields (fields : List (Option ReceiverExpr))

structure MethodDecl where
  name : Option Bytes
  id : Nat
  receiver : MethodReceiver
  doc : Except Unit Bytes

structure MethodSetResult where
  methods : Option MethodEntries
  panicked : Bool
  consumedDoc : Bool

private def methodRecv : MethodReceiver → Option Bytes
  | .absent => some []
  | .fields [none] => none
  | .fields [some receiver] => recvString receiver
  | .fields _ => recvString .other

/-- Go 1.27.0, src/go/doc/reader.go:70–100. A documented method is
    retained before inspecting the new receiver or comment. A fresh
    entry stores the declaration identity and equal Recv and Orig.
    The comment text outcome is supplied by the delegate projection. -/
def methodSetSet (methods : Option MethodEntries) (decl : Option MethodDecl)
    (preserve : Bool) : MethodSetResult :=
  let failure := MethodSetResult.mk methods true false
  let skipped := MethodSetResult.mk methods false false
  match decl with
  | none => failure
  | some decl =>
    match decl.name with
    | none => failure
    | some name =>
      let existing := ((methods.bind (· name)).join)
      if existing.any (fun entry => !entry.doc.isEmpty) then skipped
      else
        match methodRecv decl.receiver with
        | none => failure
        | some recv =>
          match decl.doc with
          | .error () => failure
          | .ok doc =>
            match methods with
            | none => failure
            | some map =>
              let entry : MethodEntry := ⟨doc, name, decl.id, recv, recv, 0⟩
              ⟨some (fun key => if key = name then some (some entry) else map key),
                false, !preserve⟩

theorem methodSetSet_documented (methods : MethodEntries) (decl : MethodDecl)
    (name : Bytes) (old : MethodEntry) (preserve : Bool)
    (named : decl.name = some name) (found : methods name = some (some old))
    (documented : old.doc ≠ []) :
    methodSetSet (some methods) (some decl) preserve = ⟨some methods, false, false⟩ := by
  simp [methodSetSet, named, found, documented]

theorem methodSetSet_install (methods : MethodEntries) (decl : MethodDecl)
    (name doc recv : Bytes) (preserve : Bool)
    (named : decl.name = some name)
    (replaceable : ((methods name).join).any (fun entry => !entry.doc.isEmpty) = false)
    (receiver : methodRecv decl.receiver = some recv) (text : decl.doc = .ok doc) :
    methodSetSet (some methods) (some decl) preserve =
      ⟨some (fun key => if key = name then some (some ⟨doc, name, decl.id, recv, recv, 0⟩)
          else methods key), false, !preserve⟩ := by
  simp only [methodSetSet, named, Option.bind_some, replaceable, Bool.false_eq_true,
    ↓reduceIte, receiver, text]

theorem methodSetSet_failure (methods : Option MethodEntries) (decl : MethodDecl)
    (name : Bytes) (preserve : Bool) (named : decl.name = some name)
    (replaceable : ((methods.bind (· name)).join).any (fun entry => !entry.doc.isEmpty) = false)
    (invalid : methodRecv decl.receiver = none ∨ decl.doc = .error () ∨ methods = none) :
    methodSetSet methods (some decl) preserve = ⟨methods, true, false⟩ := by
  simp only [methodSetSet, named, replaceable, Bool.false_eq_true, ↓reduceIte]
  rcases invalid with receiver | doc | absent
  · rw [receiver]
  · cases methodRecv decl.receiver <;> simp only [doc]
  · subst methods
    cases methodRecv decl.receiver <;> cases decl.doc <;> rfl

theorem methodSetSet_nil (methods : Option MethodEntries) (preserve : Bool)
    (decl : MethodDecl) (unnamed : decl.name = none) :
    methodSetSet methods none preserve = ⟨methods, true, false⟩ ∧
    methodSetSet methods (some decl) preserve = ⟨methods, true, false⟩ := by
  simp [methodSetSet, unnamed]

end GoLean.Go.Doc

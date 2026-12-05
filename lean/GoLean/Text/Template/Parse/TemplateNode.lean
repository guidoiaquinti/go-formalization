import GoLean.Strconv.QuoteString

namespace GoLean.Text.Template.Parse

structure TemplateNodeTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure TemplateNodeFields where
  nodeType : Int
  pos : Int
  line : Int
  tree : Option TemplateNodeTree
  name : List Nat
  pipe : Option Nat
  identity : Nat

abbrev TemplateBuffer := Option (List Nat)
abbrev TemplateWrite := Nat → List Nat → Bool × List Nat
abbrev TemplateCopyPipe := Nat → Except Unit Nat

private def templateOpening (left name : List Nat) : List Nat :=
  (left ++ [116, 101, 109, 112, 108, 97, 116, 101, 32]) ++ GoLean.Strconv.QuoteString.quote name

/-- Go 1.27.0, src/text/template/parse/node.go:999–1008.
After the opening text, only a present pipe gets a space and delegated
write. A failed pipe leaves earlier bytes and skips the right delimiter. -/
def templateNodeWriteTo (node : Option TemplateNodeFields) (builder : TemplateBuffer)
    (writePipe : TemplateWrite) : Bool × TemplateBuffer :=
  match node, builder with
  | some old, some initial =>
    match old.tree with
    | none => (false, builder)
    | some tree =>
      let before := initial ++ templateOpening tree.leftDelim old.name
      match old.pipe with
      | none => (true, some (before ++ tree.rightDelim))
      | some pipe =>
        let (ok, rendered) := writePipe pipe (before ++ [32])
        (ok, some (if ok then rendered ++ tree.rightDelim else rendered))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:993–997. -/
def templateNodeString (node : Option TemplateNodeFields) (writePipe : TemplateWrite) :
    Option (List Nat) :=
  let written := templateNodeWriteTo node (some []) writePipe
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:1010–1012. -/
def templateNodeTree (node : Option TemplateNodeFields) : Option (Option TemplateNodeTree) :=
  node.map TemplateNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:989–991 and 1014–1016.
CopyPipe returns nil for a missing pipeline. newTemplate may receive a
nil tree and always initializes the canonical template-node tag. -/
def templateNodeCopy (node : Option TemplateNodeFields) (copyPipe : TemplateCopyPipe) :
    Except Unit TemplateNodeFields := do
  let some old := node | .error ()
  let pipe ← old.pipe.mapM copyPipe
  return {old with pipe := pipe, nodeType := 17, identity := old.identity + 1}

theorem templateNodeTree_spec (node : Option TemplateNodeFields) :
    templateNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem templateNodeCopy_spec (node : Option TemplateNodeFields) (copyPipe : TemplateCopyPipe) :
    templateNodeCopy node copyPipe =
      match node with
      | none => .error ()
      | some old =>
        let result := match old.pipe with
          | none => Except.ok none
          | some pipe => (copyPipe pipe).map some
        result.map fun pipe => ⟨17, old.pos, old.line, old.tree, old.name, pipe, old.identity + 1⟩ := by
  cases node with
  | none => rfl
  | some old =>
    cases h : old.pipe with
    | none => simp [templateNodeCopy, h, Option.mapM] <;> rfl
    | some pipe => cases hcopy : copyPipe pipe <;> simp [templateNodeCopy, h, hcopy, Option.mapM] <;> rfl

theorem templateNodeWriteTo_missing (node : Option TemplateNodeFields) (builder : TemplateBuffer)
    (writePipe : TemplateWrite) (missing : (node.bind TemplateNodeFields.tree).isNone || builder.isNone) :
    templateNodeWriteTo node builder writePipe = (false, builder) := by
  cases node with
  | none => cases builder <;> rfl
  | some old => cases builder <;> cases h : old.tree <;> simp_all [templateNodeWriteTo]

theorem templateNodeWriteTo_noPipe (old : TemplateNodeFields) (tree : TemplateNodeTree)
    (initial : List Nat) (writePipe : TemplateWrite)
    (knownTree : old.tree = some tree) (noPipe : old.pipe = none) :
    templateNodeWriteTo (some old) (some initial) writePipe =
      (true, some (initial ++ tree.leftDelim ++ [116, 101, 109, 112, 108, 97, 116, 101, 32] ++
        GoLean.Strconv.QuoteString.quote old.name ++ tree.rightDelim)) := by
  simp [templateNodeWriteTo, knownTree, templateOpening, noPipe, List.append_assoc]

theorem templateNodeWriteTo_pipe (old : TemplateNodeFields) (tree : TemplateNodeTree)
    (initial rendered : List Nat) (writePipe : TemplateWrite) (pipe : Nat) (ok : Bool)
    (knownTree : old.tree = some tree) (knownPipe : old.pipe = some pipe)
    (delegated : writePipe pipe (initial ++ tree.leftDelim ++ [116, 101, 109, 112, 108, 97, 116, 101, 32] ++
      GoLean.Strconv.QuoteString.quote old.name ++ [32]) = (ok, rendered)) :
    templateNodeWriteTo (some old) (some initial) writePipe =
      (ok, some (rendered ++ if ok then tree.rightDelim else [])) := by
  simp [List.append_assoc] at delegated
  cases ok <;> simp [templateNodeWriteTo, templateOpening, knownTree, knownPipe, List.append_assoc, delegated]

theorem templateNodeString_spec (node : Option TemplateNodeFields) (writePipe : TemplateWrite) :
    templateNodeString node writePipe =
      match templateNodeWriteTo node (some []) writePipe with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold templateNodeString
  cases h : templateNodeWriteTo node (some []) writePipe with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse

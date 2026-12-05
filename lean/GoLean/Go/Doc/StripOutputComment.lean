import GoLean.Go.Doc.ExampleOutput

namespace GoLean.Go.Doc

structure StripOutputBlock where
  leftBrace : Int
  rightBrace : Int
  statementSlice : Nat

structure StripOutputBody where
  block : StripOutputBlock
  span : CommentSpan

structure StripOutputGroup where
  identity : Nat
  source : ExampleOutputComment

structure StripOutputComments where
  groups : List StripOutputGroup
  capacity : Nat

structure StripOutputResult where
  body : Option StripOutputBlock
  comments : Option StripOutputComments
  copied : Bool

private def groupIndex (body : StripOutputBody) (groups : List StripOutputGroup) : Option Nat :=
  lastComment (some body.span) (groups.map (·.source.span))

private def compactComments (groups : List StripOutputGroup) (index : Nat) :
    StripOutputComments :=
  ⟨groups.take index ++ groups.drop (index + 1), groups.length - 1⟩

/-- Go 1.27.0, src/go/doc/example.go:575–592. Reuse the recognized bit
    of exampleOutput, and recover the same pure last-comment index for
    the copy. The statement slice is shallow-copied; the comment slice
    and block are new only on recognition. A body span is a projection
    of the original AST accessors before repositioning. -/
def stripOutputComment (body : Option StripOutputBody) (comments : Option StripOutputComments) :
    Except Unit StripOutputResult := do
  let unchanged : StripOutputResult := ⟨body.map (·.block), comments, false⟩
  let some body := body | return unchanged
  let groups := (comments.map StripOutputComments.groups).getD []
  let parsed ← exampleOutput (some body.span) (groups.map (·.source))
  if !parsed.recognized then return unchanged
  let some index := groupIndex body groups | return unchanged
  let some removed := groups[index]? | return unchanged
  let next := {body.block with rightBrace := removed.source.span.start}
  return ⟨some next, some (compactComments groups index), true⟩

theorem stripOutputComment_noBody (comments : Option StripOutputComments) :
    stripOutputComment none comments = .ok ⟨none, comments, false⟩ := rfl

theorem stripOutputComment_noMatch (body : StripOutputBody) (comments : Option StripOutputComments)
    (parsed : ExampleOutputResult)
    (value : exampleOutput (some body.span) (((comments.map StripOutputComments.groups).getD []).map (·.source)) =
      .ok parsed) (unrecognized : parsed.recognized = false) :
    stripOutputComment (some body) comments = .ok ⟨some body.block, comments, false⟩ := by
  simp [stripOutputComment, value, unrecognized, bind, Except.bind]
  rfl

theorem stripOutputComment_panic (body : StripOutputBody) (comments : Option StripOutputComments)
    (failed : exampleOutput (some body.span) (((comments.map StripOutputComments.groups).getD []).map (·.source)) =
      .error ()) :
    stripOutputComment (some body) comments = .error () := by
  simp [stripOutputComment, failed, bind, Except.bind]

theorem stripOutputComment_remove (body : StripOutputBody) (comments : StripOutputComments)
    (index : Nat) (removed : StripOutputGroup) (parsed : ExampleOutputResult)
    (value : exampleOutput (some body.span) (comments.groups.map (·.source)) = .ok parsed)
    (recognized : parsed.recognized = true)
    (selected : lastComment (some body.span) (comments.groups.map (·.source.span)) = some index)
    (atIndex : comments.groups[index]? = some removed) :
    stripOutputComment (some body) (some comments) =
      .ok ⟨some ⟨body.block.leftBrace, removed.source.span.start, body.block.statementSlice⟩,
        some ⟨comments.groups.take index ++ comments.groups.drop (index + 1),
          comments.groups.length - 1⟩, true⟩ := by
  simp [stripOutputComment, value, recognized, groupIndex, selected, atIndex, compactComments,
    bind, Except.bind]
  rfl

end GoLean.Go.Doc

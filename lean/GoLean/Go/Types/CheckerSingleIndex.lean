namespace GoLean.Go.Types.CheckerSingleIndex

structure SourceSpan where
  start : Nat
  finish : Nat
  deriving DecidableEq, Repr

structure Index where
  identity : Nat
  span : SourceSpan
  deriving DecidableEq, Repr

inductive Diagnostic where
  | emptyIndexList (span : SourceSpan)
  | additionalIndex (span : SourceSpan)
  deriving DecidableEq, Repr

/-- Go 1.27.0, go/types/index.go:404–413. Preserve the first index
node. Report an empty list on the whole expression or an additional
index on the second node, with the original source span. -/
def checkerSingleIndex (whole : SourceSpan) (indices : List Index) :
    Option Index × Option Diagnostic :=
  match indices with
  | [] => (none, some (.emptyIndexList whole))
  | [first] => (some first, none)
  | first :: second :: _ => (some first, some (.additionalIndex second.span))

theorem checkerSingleIndex_empty (whole : SourceSpan) :
    checkerSingleIndex whole [] = (none, some (.emptyIndexList whole)) := rfl

theorem checkerSingleIndex_one (whole : SourceSpan) (first : Index) :
    checkerSingleIndex whole [first] = (some first, none) := rfl

theorem checkerSingleIndex_extra (whole : SourceSpan) (first second : Index) (tail : List Index) :
    checkerSingleIndex whole (first :: second :: tail) =
      (some first, some (.additionalIndex second.span)) := rfl

end GoLean.Go.Types.CheckerSingleIndex

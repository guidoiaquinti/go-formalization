import Std

namespace GoLean.Go.Doc

/-- Values obtained from the AST Pos and End methods. -/
structure CommentSpan where
  start : Int
  stop : Int

private def scanLastComment (block : CommentSpan) (index : Nat) (groups : List CommentSpan) :
    Option Nat :=
  match groups with
  | [] => none
  | current :: rest =>
    if current.start < block.start then scanLastComment block (index + 1) rest
    else if current.stop > block.stop then none
    else (scanLastComment block (index + 1) rest).or (some index)

/-- The selected slice index also represents the returned pointer identity.
    A missing result corresponds to Go's pair (0, nil).
    Source: go1.27.0, src/go/doc/example.go:595–610. -/
def lastComment (block : Option CommentSpan) (groups : List CommentSpan) : Option Nat :=
  block.bind (fun span => scanLastComment span 0 groups)

private def eligibleCommentIndices (block : CommentSpan) (index : Nat)
    (groups : List CommentSpan) : List Nat :=
  let reachable := (groups.zipIdx index).takeWhile
    (fun (group, _) => group.start < block.start || group.stop ≤ block.stop)
  (reachable.filter (fun (group, _) => block.start ≤ group.start)).map Prod.snd

private theorem scanLastComment_spec (block : CommentSpan) (groups : List CommentSpan) (index : Nat) :
    scanLastComment block index groups = (eligibleCommentIndices block index groups).getLast? := by
  induction groups generalizing index with
  | nil => rfl
  | cons current rest ih =>
    by_cases earlier : current.start < block.start
    · have skip : ¬ block.start ≤ current.start := by omega
      simp only [eligibleCommentIndices, List.zipIdx_cons, scanLastComment, earlier, ite_true,
        decide_true, Bool.true_or, List.takeWhile_cons, skip, decide_false, List.filter_cons,
        Bool.false_eq_true, ite_false]
      exact ih (index + 1)
    · have keep : block.start ≤ current.start := by omega
      by_cases over : current.stop > block.stop
      · have tooLate : ¬ current.stop ≤ block.stop := by omega
        simp [eligibleCommentIndices, List.zipIdx_cons, scanLastComment, earlier, tooLate, over]
      · have within : current.stop ≤ block.stop := by omega
        simp only [eligibleCommentIndices, List.zipIdx_cons, scanLastComment, earlier, over,
          ite_false, ite_true, decide_false, within, decide_true, Bool.false_or,
          List.takeWhile_cons, keep, List.filter_cons, List.map_cons, List.getLast?_cons]
        rw [ih]
        change _ = some ((eligibleCommentIndices block (index + 1) rest).getLast?.getD index)
        cases (eligibleCommentIndices block (index + 1) rest).getLast? <;> rfl

theorem lastComment_spec (block : Option CommentSpan) (groups : List CommentSpan) :
    lastComment block groups = block.bind
      (fun span => (eligibleCommentIndices span 0 groups).getLast?) := by
  cases block with
  | none => rfl
  | some span => exact scanLastComment_spec span groups 0

end GoLean.Go.Doc

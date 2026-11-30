import GoLean.Html.Template.Pipeline

namespace GoLean.Html.Template

open ContextMetadata (Context contextEq)

inductive JoinError where
  | branch
  | bounds

/-- Go 1.27.0 html/template/escape.go:471–518. A nudge takes the
context out of the three states that permit nudging, so one retry suffices.
The branch diagnostic is projected onto its error category. -/
def join (left right : Context) : Except JoinError Context :=
  go true left right
where
  go (retry : Bool) (a b : Context) : Except JoinError Context :=
    if a.state == 27 then .ok a
    else if b.state == 27 then .ok b
    else if a.state == 30 then .ok b
    else if b.state == 30 then .ok a
    else if contextEq a b then .ok a
    else
      let url := { a with urlPart := b.urlPart }
      if contextEq url b then .ok { url with urlPart := 3 }
      else
        let js := { a with jsCtx := b.jsCtx }
        if contextEq js b then .ok { js with jsCtx := 2 }
        else if retry then
          match Pipeline.nudge a, Pipeline.nudge b with
          | some c, some d =>
            if contextEq c a && contextEq d b then .error .branch
            else go false c d
          | _, _ => .error .bounds
        else .error .branch
  termination_by if retry then 1 else 0

theorem join_firstError (a b : Context) (failed : a.state = 27) :
    join a b = .ok a := by
  simp [join, join.go, failed]

theorem join_leftDead (a b : Context) (dead : a.state = 30) :
    join a b = .ok b := by
  simp [join, join.go, dead]

theorem join_urlAmbiguity :
    join {state := 8, delim := 3} {state := 8, delim := 3, urlPart := 1} =
      .ok {state := 8, delim := 3, urlPart := 3} := by
  simp [join, join.go, contextEq]

theorem join_jsAmbiguity :
    join {state := 10} {state := 10, jsCtx := 1} =
      .ok {state := 10, jsCtx := 2} := by
  simp [join, join.go, contextEq]

theorem join_nudgedValue :
    join {state := 4} {state := 7, delim := 3} = .ok {state := 7, delim := 3} := by
  simp [join, join.go, contextEq, Pipeline.nudge, MarkupTransitions.attrStartState]

end GoLean.Html.Template

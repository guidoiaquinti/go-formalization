import Init.Data.List.TakeDrop

namespace GoLean.Go.Doc

structure MatchFieldName where
  bytes : List Nat
  /-- Observed result of this invocation. None denotes a callback panic. -/
  reply : Option Bool

abbrev MatchFieldList := Option (List (Option (List (Option MatchFieldName))))

private def matchFieldNames (fields : MatchFieldList) : List (Option MatchFieldName) :=
  (fields.getD []).flatMap fun field => field.getD [none]

private def scanFieldNames (callback : Bool) :
    List (Option MatchFieldName) → Except Unit Bool × List (List Nat)
  | [] => (.ok false, [])
  | none :: _ => (.error (), [])
  | some name :: rest =>
    if !callback then (.error (), []) else
      match name.reply with
      | none => (.error (), [name.bytes])
      | some true => (.ok true, [name.bytes])
      | some false =>
        let (result, calls) := scanFieldNames callback rest
        (result, name.bytes :: calls)

/-- Go 1.27.0, src/go/doc/filter.go:11–22. The scan enters fields and
then their names in order; an unnamed field makes no callback. -/
def matchFields (fields : MatchFieldList) (callback : Bool) :
    Except Unit Bool × List (List Nat) :=
  scanFieldNames callback (matchFieldNames fields)

private def rejected (callback : Bool) (cell : Option MatchFieldName) : Bool :=
  callback && (cell.bind MatchFieldName.reply == some false)

private def finalFieldResult (callback : Bool) : Option (Option MatchFieldName) → Except Unit Bool
  | none => .ok false
  | some cell =>
    if callback then ((cell.bind MatchFieldName.reply).elim (.error ()) .ok) else .error ()

private def fieldCall (callback : Bool) (cell : Option MatchFieldName) : Option (List Nat) :=
  if callback then cell.map MatchFieldName.bytes else none

private theorem scanFieldNames_spec (callback : Bool) (names : List (Option MatchFieldName)) :
    let rejections := names.takeWhile (rejected callback)
    let stop := (names.drop rejections.length).head?
    scanFieldNames callback names =
      (finalFieldResult callback stop,
        (rejections ++ stop.toList).filterMap (fieldCall callback)) := by
  induction names with
  | nil => rfl
  | cons name tail ih =>
    cases name with
    | none => cases callback <;> rfl
    | some name =>
      cases callback
      · rfl
      · cases reply : name.reply with
        | none => simp [scanFieldNames, rejected, finalFieldResult, fieldCall, reply]
        | some keep =>
          cases keep <;> simp [scanFieldNames, rejected, finalFieldResult, fieldCall, reply, ih]

theorem matchFields_spec (fields : MatchFieldList) (callback : Bool) :
    let names := (fields.getD []).flatMap (fun field => field.getD [none])
    let rejections := names.takeWhile (rejected callback)
    let stop := (names.drop rejections.length).head?
    matchFields fields callback =
      (finalFieldResult callback stop,
        (rejections ++ stop.toList).filterMap (fieldCall callback)) :=
  scanFieldNames_spec callback _

end GoLean.Go.Doc

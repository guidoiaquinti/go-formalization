namespace GoLean.Html.Template

private def replacement : Nat → Option (List Nat)
  | 0 => some [239, 191, 189]
  | 34 => some [38, 35, 51, 52, 59]
  | 39 => some [38, 35, 51, 57, 59]
  | 38 => some [38, 97, 109, 112, 59]
  | 60 => some [38, 108, 116, 59]
  | 62 => some [38, 103, 116, 59]
  | _ => none

private def writes (pending : List Nat) : List Nat → List (List Nat)
  | [] => [pending.reverse]
  | byte :: rest =>
    match replacement byte with
    | none => writes (byte :: pending) rest
    | some escaped => pending.reverse :: escaped :: writes [] rest

/-- Go 1.27.0 html/template/escape.go:976–978 forwards to
text/template/funcs.go:599–634. Each list is one Write argument, even when empty. -/
def htmlEscapeWrites (input : List Nat) : List (List Nat) := writes [] input

/-- Go 1.27.0 html/template/escape.go:981–983 and text/template/funcs.go:637–645.
This models the resulting string bytes. -/
def htmlEscapeString (input : List Nat) : List Nat :=
  if input.any (fun byte => (replacement byte).isSome) then
    (htmlEscapeWrites input).flatten
  else input

private def escapedByte (byte : Nat) : List Nat :=
  (replacement byte).getD [byte]

private theorem writes_flatten (input pending : List Nat) :
    (writes pending input).flatten = pending.reverse ++ input.flatMap escapedByte := by
  induction input generalizing pending with
  | nil => simp [writes]
  | cons byte rest ih =>
    cases found : replacement byte <;>
      simp [writes, found, ih, escapedByte, List.reverse_cons, List.append_assoc]

private theorem flatMap_clean (input : List Nat)
    (clean : input.any (fun byte => (replacement byte).isSome) = false) :
    input.flatMap escapedByte = input := by
  induction input with
  | nil => rfl
  | cons byte rest ih =>
    cases found : replacement byte with
    | none =>
      have tail : rest.any (fun byte => (replacement byte).isSome) = false := by
        simpa [found] using clean
      simp [escapedByte, found, ih tail]
    | some replacementBytes => simp [found] at clean

theorem htmlEscapeWrites_empty : htmlEscapeWrites [] = [[]] := rfl

theorem htmlEscapeWrites_special (byte : Nat) (input escaped : List Nat)
    (special : replacement byte = some escaped) :
    htmlEscapeWrites (byte :: input) = [] :: escaped :: htmlEscapeWrites input := by
  simp [htmlEscapeWrites, writes, special]

theorem htmlEscapeString_bytes (input : List Nat) :
    htmlEscapeString input = input.flatMap escapedByte := by
  unfold htmlEscapeString
  split
  · simpa [htmlEscapeWrites] using writes_flatten input []
  · rename_i clean
    exact (flatMap_clean input (Bool.eq_false_iff.mpr clean)).symm

end GoLean.Html.Template

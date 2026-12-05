namespace GoLean.IO

/-- Go 1.27.0 io/io.go:709 onward. Models the bytes from every read in
order. Tag 1 is EOF and tag 0 means no error. Growth is abstracted. -/
def readAll : List (List α × Nat) → List α × Nat
  | [] => ([], 0)
  | (bytes, failure) :: rest =>
    if failure = 0 then
      let (later, err) := readAll rest
      (bytes ++ later, err)
    else (bytes, if failure = 1 then 0 else failure)

theorem readAll_eof (bytes : List α) (rest : List (List α × Nat)) :
    readAll ((bytes, 1) :: rest) = (bytes, 0) := rfl

theorem readAll_error (bytes : List α) (failure : Nat) (rest : List (List α × Nat))
    (nonzero : failure ≠ 0) (notEOF : failure ≠ 1) :
    readAll ((bytes, failure) :: rest) = (bytes, failure) := by
  simp [readAll, nonzero, notEOF]

/-- Concatenate the complete successful prefix, then include the bytes from
the first failing read. Exhaustion and EOF return no error. -/
def readAllScriptSpec (steps : List (List α × Nat)) : List α × Nat :=
  let successful := steps.takeWhile (fun step => step.2 == 0)
  let firstFailure := (steps.dropWhile (fun step => step.2 == 0)).head?
  let prefixBytes := successful.flatMap Prod.fst
  match firstFailure with
  | none => (prefixBytes, 0)
  | some (bytes, tag) => (prefixBytes ++ bytes, if 1 < tag then tag else 0)

theorem readAll_scriptSpec (steps : List (List α × Nat)) :
    readAll steps = readAllScriptSpec steps := by
  induction steps with
  | nil => rfl
  | cons step rest ih =>
    obtain ⟨bytes, tag⟩ := step
    by_cases success : tag = 0
    · subst tag
      simp only [readAll, ite_true, ih, readAllScriptSpec, List.takeWhile_cons,
        List.dropWhile_cons, beq_self_eq_true, List.flatMap_cons]
      cases (rest.dropWhile fun step => step.2 == 0).head? with
      | none => rfl
      | some step => cases step <;> simp [List.append_assoc]
    · have failure : (tag == 0) = false := by simp [success]
      simp only [readAll, success, ite_false, readAllScriptSpec, List.takeWhile_cons,
        List.dropWhile_cons, failure, Bool.false_eq_true, List.flatMap_nil,
        List.head?_cons, List.nil_append]
      by_cases eof : tag = 1
      · simp [eof]
      · have other : 1 < tag := by omega
        simp [eof, other]

end GoLean.IO

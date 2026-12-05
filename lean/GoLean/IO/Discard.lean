namespace GoLean.IO

/-- Go 1.27.0 io/io.go:647–649. The sink ignores the supplied bytes. -/
def discardWrite (bytes : List α) : Nat × Option Unit :=
  (bytes.length, none)

theorem discardWrite_result (bytes : List α) :
    discardWrite bytes = (bytes.length, none) := rfl

/-- Go 1.27.0 io/io.go:651–653. Go string length counts bytes. -/
def discardWriteString (bytes : List α) : Nat × Option Unit :=
  discardWrite bytes

theorem discardWriteString_result (bytes : List α) :
    discardWriteString bytes = (bytes.length, none) := rfl

/-- Go 1.27.0 io/io.go:662–676. Models finite reader responses, including
the count from the terminating read. A missing explicit end means EOF. -/
def discardReadFrom (reads : List (Nat × Option α)) (eof : α) [DecidableEq α] :
    Nat × Option α :=
  match reads with
  | [] => (0, none)
  | (n, some failure) :: _ => (n, if failure = eof then none else some failure)
  | (n, none) :: rest =>
    let (total, failure) := discardReadFrom rest eof
    (n + total, failure)

theorem discardReadFrom_eof (n : Nat) (rest : List (Nat × Option α))
    (eof : α) [DecidableEq α] :
    discardReadFrom ((n, some eof) :: rest) eof = (n, none) := by
  simp [discardReadFrom]

theorem discardReadFrom_error (n : Nat) (rest : List (Nat × Option α))
    (eof failure : α) [DecidableEq α] (different : failure ≠ eof) :
    discardReadFrom ((n, some failure) :: rest) eof = (n, some failure) := by
  simp [discardReadFrom, different]


/-- Successful reads contribute their counts before the first error. The
first failing read also contributes its count, and later reads are ignored. -/
def discardReadFromSchedule (reads : List (Nat × Option α)) (eof : α) [DecidableEq α] :
    Nat × Option α :=
  let successful := reads.takeWhile fun read => read.2.isNone
  let total := (successful.map Prod.fst).sum
  match (reads.dropWhile fun read => read.2.isNone).head? with
  | none => (total, none)
  | some (count, failure) => (total + count, failure.filter fun err => decide (err ≠ eof))

theorem discardReadFrom_schedule (reads : List (Nat × Option α)) (eof : α) [DecidableEq α] :
    discardReadFrom reads eof = discardReadFromSchedule reads eof := by
  induction reads with
  | nil => rfl
  | cons step rest ih =>
    rcases step with ⟨count, failure⟩
    cases failure with
    | none =>
      simp only [discardReadFrom, ih, discardReadFromSchedule, List.takeWhile_cons,
        List.dropWhile_cons, Option.isNone_none, eq_self, ite_true, List.map_cons,
        List.sum_cons]
      cases (rest.dropWhile fun read => read.2.isNone).head? with
      | none => rfl
      | some step => cases step <;> simp [Nat.add_assoc]

    | some failure =>
      by_cases endOfFile : failure = eof <;>
        simp [discardReadFrom, discardReadFromSchedule, Option.filter, endOfFile]

end GoLean.IO

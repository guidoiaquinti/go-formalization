namespace GoLean.Sync

structure FatalResult where
  diagnostic : List Nat
  exitStatus : Nat
  unwinds : Bool

private def fatalPrefix : List Nat :=
  "fatal error: ".toList.map Char.toNat

/-- Go 1.27.0 src/sync/runtime.go:59, src/runtime/panic.go:1173–1176,
1253–1268, and src/runtime/error.go:312–324. Models message bytes and
default fatal termination in an ordinary call without an active panic. -/
def fatal (message : List Nat) : FatalResult :=
  ⟨fatalPrefix ++ (message.flatMap fun byte => if byte = 10 then [10, 9] else [byte]) ++ [10],
    2, false⟩

theorem fatal_noUnwind (message : List Nat) :
    (fatal message).exitStatus = 2 ∧ (fatal message).unwinds = false := ⟨rfl, rfl⟩

theorem fatal_indent (message : List Nat) :
    (fatal (10 :: message)).diagnostic =
      fatalPrefix ++ [10, 9] ++
        (message.flatMap fun byte => if byte = 10 then [10, 9] else [byte]) ++ [10] := by
  simp [fatal, List.append_assoc]

structure ThrowResult where
  termination : FatalResult
  runtimeFrames : Bool

/-- Go 1.27.0 src/sync/runtime.go:58, src/runtime/panic.go:1168–1171,
1234–1244, and src/runtime/runtime1.go:40–54. Unlike a user fatal, a
runtime throw includes runtime frames even with GOTRACEBACK=none. -/
def throw (message : List Nat) : ThrowResult :=
  ⟨fatal message, true⟩

theorem throw_diagnostic (message : List Nat) :
    (throw message).termination.diagnostic = (fatal message).diagnostic := rfl

theorem throw_termination (message : List Nat) :
    (throw message).termination.exitStatus = 2 ∧
    (throw message).termination.unwinds = false ∧ (throw message).runtimeFrames = true :=
  ⟨rfl, rfl, rfl⟩

end GoLean.Sync

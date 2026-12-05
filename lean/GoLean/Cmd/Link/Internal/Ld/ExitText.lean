namespace GoLean.Cmd.Link.Internal.Ld.ExitText

structure Callback where
  id : Nat
  action : Nat

/-- Go 1.27.0 src/cmd/link/internal/ld/util.go:16–18. Queue a callback without running it. -/
def atExit (queue : List Callback) (cb : Callback) : List Callback := queue ++ [cb]

structure ExitResult where
  trace : List Nat
  pending : List Callback
  panicCode : Nat

private def runCallbacks (queue : List Callback) : List Callback → ExitResult
  | [] => ⟨[], [], 0⟩
  | cb :: rest =>
    if cb.action = 3 then ⟨[], queue, 2⟩
    else if cb.action = 2 then ⟨[cb.id], queue, 1⟩
    else
      let queue := if cb.action = 1 then atExit queue ⟨cb.id+100, 0⟩ else queue
      let next := runCallbacks queue rest
      {next with trace := cb.id :: next.trace}

/-- Go 1.27.0 src/cmd/link/internal/ld/util.go:21–26. Execute the
queued callbacks in reverse. Clear the global queue only after success. -/
def runAtExitFuncs (queue : List Callback) : ExitResult :=
  runCallbacks queue queue.reverse

/-- Go 1.27.0 src/cmd/link/internal/ld/util.go:87–97. Remove only
the literal space byte at either end. -/
def artrim (input : List Nat) : List Nat :=
  ((input.dropWhile (· == 32)).reverse.dropWhile (· == 32)).reverse

private def packedWord (input : List Nat) : Nat :=
  (input.take 4).reverse.foldl (fun word byte => word*256+byte) 0

/-- Go 1.27.0 src/cmd/link/internal/ld/util.go:99–105. Write each
little-endian word until input ends or destination bounds panic. -/
def stringToUint32 : List Nat → List Nat → Bool × List Nat
  | [], dest => (false, dest)
  | _ :: _, [] => (true, [])
  | b :: rest, _ :: tail =>
    let input := b :: rest
    let word := packedWord input
    let (panicked, tail) := stringToUint32 (input.drop 4) tail
    (panicked, word :: tail)
termination_by _input dest => dest.length

theorem atExit_empty (cb : Callback) : atExit [] cb = [cb] := rfl
theorem runAtExitFuncs_empty : runAtExitFuncs [] = ⟨[], [], 0⟩ := rfl
theorem artrim_spaces : artrim [32,32] = [] := rfl
theorem stringToUint32_empty (dest : List Nat) : stringToUint32 [] dest = (false, dest) := by
  simp [stringToUint32]

end GoLean.Cmd.Link.Internal.Ld.ExitText

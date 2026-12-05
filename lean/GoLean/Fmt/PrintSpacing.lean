namespace GoLean.Fmt

/-- Argument text is the result of default-verb formatting. The flag
records the argument's reflected string kind, independently of its text. -/
structure SpacedArgument where
  isString : Bool
  bytes : List Nat

private def spacedTail (previousString : Bool) : List SpacedArgument → List Nat
  | [] => []
  | arg :: rest =>
    (if previousString || arg.isString then [] else [32]) ++
      arg.bytes ++ spacedTail arg.isString rest

/-- Go 1.27.0 fmt/print.go:1185–1196. -/
def ppDoPrint (prefixBytes : List Nat) (args : List SpacedArgument) : List Nat :=
  prefixBytes ++ spacedTail true args

/-- Go 1.27.0 fmt/print.go:1200–1208. -/
def ppDoPrintln (prefixBytes : List Nat) (args : List SpacedArgument) : List Nat :=
  prefixBytes ++ ((args.map SpacedArgument.bytes).intersperse [32]).flatten ++ [10]

/-- Go 1.27.0 fmt/print.go:269–275. -/
def sprint (args : List SpacedArgument) : List Nat := ppDoPrint [] args

/-- Go 1.27.0 fmt/print.go:312–318. -/
def sprintln (args : List SpacedArgument) : List Nat := ppDoPrintln [] args

/-- Go 1.27.0 fmt/print.go:280–286. -/
def appendPrint (dst : List Nat) (args : List SpacedArgument) : List Nat :=
  dst ++ ppDoPrint [] args

/-- Go 1.27.0 fmt/print.go:323–329. -/
def appendPrintln (dst : List Nat) (args : List SpacedArgument) : List Nat :=
  dst ++ ppDoPrintln [] args

/-- Go 1.27.0 fmt/print.go:252–258. The writer returns the count and an error label. -/
def fprint (write : List Nat → Nat × Nat) (args : List SpacedArgument) :
    List Nat × Nat × Nat :=
  let bytes := ppDoPrint [] args
  (bytes, write bytes)

/-- Go 1.27.0 fmt/print.go:295–301. -/
def fprintln (write : List Nat → Nat × Nat) (args : List SpacedArgument) :
    List Nat × Nat × Nat :=
  let bytes := ppDoPrintln [] args
  (bytes, write bytes)

/-- Go 1.27.0 fmt/print.go:263–265. The write callback is the current stdout. -/
def printStdout (stdout : List Nat → Nat × Nat) (args : List SpacedArgument) :
    List Nat × Nat × Nat := fprint stdout args

/-- Go 1.27.0 fmt/print.go:306–308. -/
def printlnStdout (stdout : List Nat → Nat × Nat) (args : List SpacedArgument) :
    List Nat × Nat × Nat := fprintln stdout args

theorem printStdout_result (stdout : List Nat → Nat × Nat) (args : List SpacedArgument) :
    (printStdout stdout args).2 = stdout (ppDoPrint [] args) := rfl

theorem printlnStdout_result (stdout : List Nat → Nat × Nat) (args : List SpacedArgument) :
    (printlnStdout stdout args).2 = stdout (ppDoPrintln [] args) := rfl

theorem appendPrint_prefix (dst : List Nat) (args : List SpacedArgument) :
    (appendPrint dst args).take dst.length = dst := by simp [appendPrint]

theorem appendPrintln_prefix (dst : List Nat) (args : List SpacedArgument) :
    (appendPrintln dst args).take dst.length = dst := by simp [appendPrintln]

theorem fprint_writer_result (write : List Nat → Nat × Nat) (args : List SpacedArgument) :
    (fprint write args).2 = write (ppDoPrint [] args) := rfl

theorem fprintln_writer_result (write : List Nat → Nat × Nat) (args : List SpacedArgument) :
    (fprintln write args).2 = write (ppDoPrintln [] args) := rfl

theorem ppDoPrint_prefix (prefixBytes : List Nat) (args : List SpacedArgument) :
    (ppDoPrint prefixBytes args).take prefixBytes.length = prefixBytes := by
  simp [ppDoPrint]

theorem ppDoPrintln_newline (prefixBytes : List Nat) (args : List SpacedArgument) :
    (ppDoPrintln prefixBytes args).getLast? = some 10 := by
  simp [ppDoPrintln]

theorem sprint_empty : sprint [] = [] := rfl
theorem sprintln_empty : sprintln [] = [10] := rfl

end GoLean.Fmt

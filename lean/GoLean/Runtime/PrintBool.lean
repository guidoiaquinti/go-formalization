namespace GoLean.Runtime.PrintBool

/-- Observable bytes emitted by runtime.printbool. -/
def printbool (value : Bool) : String :=
  if value then "true" else "false"

theorem printbool_false : printbool false = "false" := rfl
theorem printbool_true : printbool true = "true" := rfl

end GoLean.Runtime.PrintBool

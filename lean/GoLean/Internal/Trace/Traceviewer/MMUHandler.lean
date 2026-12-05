namespace GoLean.Internal.Trace.Traceviewer

inductive MMURoute where
  | plot
  | details
  | page
  deriving DecidableEq

/-- Dispatch on the value selected by FormValue.
Go 1.27.0, src/internal/trace/traceviewer/mmu.go, lines 43–60. -/
def mmuHandler (mode : String) : MMURoute :=
  if mode == "plot" then .plot
  else if mode == "details" then .details
  else .page

theorem mmuHandler_page (mode : String) (plot : mode ≠ "plot")
    (details : mode ≠ "details") : mmuHandler mode = .page := by
  simp [mmuHandler, plot, details]

end GoLean.Internal.Trace.Traceviewer

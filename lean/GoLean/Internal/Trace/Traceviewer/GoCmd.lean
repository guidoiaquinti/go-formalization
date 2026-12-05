namespace GoLean.Internal.Trace.Traceviewer

/-- Select the Go command for a normalized, absolute toolchain root. -/
def goCmd (windows : Bool) (root : String) (hasStat : Bool) : String :=
  if hasStat then
    let sep := if windows then "\\" else "/"
    let rootWithSeparator := if root.endsWith sep then root else root ++ sep
    rootWithSeparator ++ "bin" ++ sep ++ (if windows then "go.exe" else "go")
  else "go"

theorem goCmd_fallback (windows : Bool) (root : String) :
    goCmd windows root false = "go" := rfl

end GoLean.Internal.Trace.Traceviewer

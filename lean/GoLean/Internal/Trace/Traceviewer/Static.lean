namespace GoLean.Internal.Trace.Traceviewer

inductive StaticResponse where
  | traceViewer
  | webComponents
  | missing
  deriving DecidableEq

/-- Select the embedded asset for a canonical file path. -/
def staticHandler (path : String) : StaticResponse :=
  if path == "/static/trace_viewer_full.html" then .traceViewer
  else if path == "/static/webcomponents.min.js" then .webComponents
  else .missing

theorem staticHandler_assets :
    staticHandler "/static/trace_viewer_full.html" = .traceViewer ∧
    staticHandler "/static/webcomponents.min.js" = .webComponents := by decide

end GoLean.Internal.Trace.Traceviewer

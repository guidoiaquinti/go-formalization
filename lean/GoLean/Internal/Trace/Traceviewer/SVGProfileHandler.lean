namespace GoLean.Internal.Trace.Traceviewer

structure ProfileEffects where
  create : Bool := true
  records : Bool := true
  write : Bool := true
  flush : Bool := true
  close : Bool := true
  render : Bool := true

structure ProfileResponse where
  status : Nat
  contentType : String
  pprofError : Bool
  outcome : String

/-- Go 1.27.0, src/internal/trace/traceviewer/pprof.go:25–82.
The outcomes represent the effects as observed by the handler. Error responses
assume the response has not yet been committed. -/
def svgProfileHandler (raw : String) (effects : ProfileEffects) : ProfileResponse :=
  let failure := fun pprof stage => ⟨500, "text/plain; charset=utf-8", pprof, stage⟩
  if !raw.isEmpty then
    if !effects.records then failure true "get records"
    else if !effects.write then failure true "write profile"
    else ⟨200, "application/octet-stream", false, "profile"⟩
  else if !effects.create then failure false "create temp file"
  else if !effects.records then failure false "generate profile"
  else if !effects.write then failure false "write profile"
  else if !effects.flush then failure false "flush temp file"
  else if !effects.close then failure false "close temp file"
  else if !effects.render then failure false "execute go tool pprof"
  else ⟨200, "image/svg+xml", false, "svg"⟩

theorem svgProfileHandler_rawBypassesTemp (raw : String) (effects : ProfileEffects)
    (nonempty : raw.isEmpty = false) :
    svgProfileHandler raw {effects with create := false} = svgProfileHandler raw effects := by
  simp [svgProfileHandler, nonempty]

end GoLean.Internal.Trace.Traceviewer

namespace GoLean.Runtime.StartupEnv

/-- Unix exact-key scan after normal environment initialization.
Go 1.27.0 runtime/env_posix.go:9–19. -/
def gogetenv (env : List String) (key : String) : String :=
  let matchStart := key ++ "="
  match env.find? (fun entry => entry.startsWith matchStart) with
  | none => ""
  | some entry => (entry.drop matchStart.length).toString

/-- Lookup in the startup's raw environment on systems providing it.
Go 1.27.0 runtime/proc.go:801–834. -/
def getGodebugEarly (supported : Bool) (env : List String) : String × Bool :=
  if supported then (gogetenv env "GODEBUG", true) else ("", false)

theorem gogetenv_empty (key : String) : gogetenv [] key = "" := rfl
theorem getGodebugEarly_supported (env : List String) :
    getGodebugEarly true env = (gogetenv env "GODEBUG", true) := rfl

end GoLean.Runtime.StartupEnv

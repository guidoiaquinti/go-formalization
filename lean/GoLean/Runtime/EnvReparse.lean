import GoLean.Runtime.DebugParsers

namespace GoLean.Runtime.EnvReparse

/-- Go 1.27.0 runtime/runtime1.go:100–102. Runtime startup entries are
exposed in their original order. This model projects the slice contents. -/
def environ (entries : List String) : List String := entries

/-- Go 1.27.0 runtime/runtime1.go:460–472. Atomic diagnostic fields are set
from the environment, then the compile default if unseen, then reset if unseen. -/
def reparsedebugvars (env defaults key : String) (initial : Int) : Int :=
  let (fromEnv, seen) := DebugParsers.parsegodebug env key initial true false
  let (fromDefault, seen) := DebugParsers.parsegodebug defaults key fromEnv true seen
  if seen then fromDefault else 0

theorem environ_preserves (entries : List String) : environ entries = entries := rfl
theorem reparse_env_seen (env defaults key : String) (initial value : Int)
    (h : DebugParsers.parsegodebug env key initial true false = (value, true)) :
    reparsedebugvars env defaults key initial = value := by
  simp [reparsedebugvars, h, DebugParsers.parsegodebug_seen]

theorem reparse_default_seen (env defaults key : String) (initial prior value : Int)
    (hEnv : DebugParsers.parsegodebug env key initial true false = (prior, false))
    (hDefault : DebugParsers.parsegodebug defaults key prior true false = (value, true)) :
    reparsedebugvars env defaults key initial = value := by
  simp [reparsedebugvars, hEnv, hDefault]

theorem reparse_unseen_reset (env defaults key : String) (initial prior fallback : Int)
    (hEnv : DebugParsers.parsegodebug env key initial true false = (prior, false))
    (hDefault : DebugParsers.parsegodebug defaults key prior true false = (fallback, false)) :
    reparsedebugvars env defaults key initial = 0 := by
  simp [reparsedebugvars, hEnv, hDefault]

end GoLean.Runtime.EnvReparse

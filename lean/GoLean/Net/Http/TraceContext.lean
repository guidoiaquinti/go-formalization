namespace GoLean.Net.Http.Trace

inductive TraceValue where
  | trace (hooks : BitVec 5)
  | other

def contextClientTrace : TraceValue → Option (BitVec 5)
  | .trace hooks => some hooks
  | .other => none

def hasNetHooks (trace : Option (BitVec 5)) : Bool :=
  trace.any (fun hooks => hooks.toNat % 16 != 0)

def withClientTrace (parent : TraceValue) (fresh : Option (BitVec 5)) :
    Option (BitVec 5 × Bool) :=
  fresh.map fun hooks =>
    let combined := hooks ||| (contextClientTrace parent).getD 0
    (combined, hasNetHooks (some combined))

theorem contextClientTrace_other : contextClientTrace .other = none := rfl
theorem hasNetHooks_nil : hasNetHooks none = false := rfl
theorem withClientTrace_nil (parent : TraceValue) : withClientTrace parent none = none := rfl

end GoLean.Net.Http.Trace

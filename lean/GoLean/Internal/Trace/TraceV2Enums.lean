namespace GoLean.Internal.Trace.TraceV2

/-- Go 1.27.0 reserves event numbers 128 through 136 for experiments. -/
def experimental (event : BitVec 8) : Bool :=
  event.toNat > 127 && event.toNat < 137

def experiments : List String := ["None", "AllocFree"]

def goStatusString : Nat → String
  | 1 => "Runnable"
  | 2 => "Running"
  | 3 => "Syscall"
  | 4 => "Waiting"
  | _ => "Bad"

def procStatusString : Nat → String
  | 1 => "Running"
  | 2 => "Idle"
  | 3 => "Syscall"
  | 4 => "SyscallAbandoned"
  | _ => "Bad"

theorem experimental_bounds (event : BitVec 8) :
    experimental event = true ↔ 128 ≤ event.toNat ∧ event.toNat ≤ 136 := by
  simp only [experimental, Bool.and_eq_true, decide_eq_true_eq]
  omega

theorem experiments_order : experiments = ["None", "AllocFree"] := rfl

theorem goStatusString_unknown (status : Nat) (unknown : status > 4) :
    goStatusString status = "Bad" := by
  simp [goStatusString]; split <;> first | omega | rfl

theorem procStatusString_unknown (status : Nat) (unknown : status > 4) :
    procStatusString status = "Bad" := by
  simp [procStatusString]; split <;> first | omega | rfl

end GoLean.Internal.Trace.TraceV2

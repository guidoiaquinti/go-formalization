namespace GoLean.Compiler.IRMiniInit

/-- A Nodes slice view. The backing token is absent for a nil slice. -/
structure View where
  backing : Option Nat
  len : Nat
  cap : Nat

structure Node where
  init : View
  tag : Nat

def exprInit (n : Node) : View := n.init
def stmtInit (n : Node) : View := n.init
def exprSetInit (n : Node) (x : View) : Node := { n with init := x }
def stmtSetInit (n : Node) (x : View) : Node := { n with init := x }

-- The returned pointer designates this receiver's init field. A write through
-- that pointer replaces the same field while preserving the receiver tag.
def exprPtrInit (n : Node) (x : View) : Nat × View × Node :=
  (n.tag, n.init, { n with init := x })
def stmtPtrInit (n : Node) (x : View) : Nat × View × Node :=
  (n.tag, n.init, { n with init := x })

theorem exprInit_value (n : Node) : exprInit n = n.init := rfl
theorem stmtInit_value (n : Node) : stmtInit n = n.init := rfl
theorem exprSetInit_value (n : Node) (x : View) : exprSetInit n x = ⟨x, n.tag⟩ := rfl
theorem stmtSetInit_value (n : Node) (x : View) : stmtSetInit n x = ⟨x, n.tag⟩ := rfl
theorem exprPtrInit_value (n : Node) (x : View) :
    exprPtrInit n x = (n.tag, n.init, ⟨x, n.tag⟩) := rfl
theorem stmtPtrInit_value (n : Node) (x : View) :
    stmtPtrInit n x = (n.tag, n.init, ⟨x, n.tag⟩) := rfl

end GoLean.Compiler.IRMiniInit

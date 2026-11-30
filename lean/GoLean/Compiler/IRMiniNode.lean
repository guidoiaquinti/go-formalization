import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRMiniNode

/-- Resolved miniNode metadata from Go 1.27.0 cmd/compile/internal/ir/mini.go.
    Position uses an opaque identity token. -/
structure Metadata where
  op : Nat
  pos : Nat
  esc : BitVec 16
  bits : BitVec 8

def nodeOp (n : Metadata) : Nat := n.op
def nodePos (n : Metadata) : Nat := n.pos
def nodeSetPos (n : Metadata) (x : Nat) : Metadata := { n with pos := x }
def nodeEsc (n : Metadata) : BitVec 16 := n.esc
def nodeSetEsc (n : Metadata) (x : BitVec 16) : Metadata := { n with esc := x }
def nodeTypecheck (n : Metadata) : Nat := n.bits.toNat % 4
def nodeSetTypecheck (n : Metadata) (x : BitVec 8) : Metadata :=
  { n with bits := (n.bits &&& 0xfc) ||| x }
def nodeWalked (n : Metadata) : Bool := n.bits.toNat.testBit 2
def nodeSetWalked (n : Metadata) (x : Bool) : Metadata :=
  { n with bits := if x then n.bits ||| 4 else n.bits &&& 0xfb }
def nodeInit (_ : Metadata) : List Nat := []
def nodeType (_ : Metadata) : Option Nat := none
def nodeSym (_ : Metadata) : Option Nat := none

theorem nodeOp_value (n : Metadata) : nodeOp n = n.op := rfl
theorem nodePos_value (n : Metadata) : nodePos n = n.pos := rfl
theorem nodeSetPos_roundtrip (n : Metadata) (x : Nat) : nodePos (nodeSetPos n x) = x := rfl
theorem nodeEsc_value (n : Metadata) : nodeEsc n = n.esc := rfl
theorem nodeSetEsc_roundtrip (n : Metadata) (x : BitVec 16) : nodeEsc (nodeSetEsc n x) = x := rfl
theorem nodeTypecheck_low : nodeTypecheck ⟨0,0,0,0xfe⟩ = 2 := rfl
theorem nodeSetTypecheck_preserves : (nodeSetTypecheck ⟨0,0,0,0xfd⟩ 2).bits = 0xfe := rfl
theorem nodeWalked_bit : nodeWalked ⟨0,0,0,0x04⟩ = true := rfl
theorem nodeSetWalked_clears : (nodeSetWalked ⟨0,0,0,0xfe⟩ false).bits = 0xfa := rfl
theorem nodeInit_empty (n : Metadata) : nodeInit n = [] := rfl
theorem nodeType_nil (n : Metadata) : nodeType n = none := rfl
theorem nodeSym_nil (n : Metadata) : nodeSym n = none := rfl

end GoLean.Compiler.IRMiniNode

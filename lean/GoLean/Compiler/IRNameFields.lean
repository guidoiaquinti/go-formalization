import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRNameFields

structure Metadata where
  subOp : BitVec 8
  offset : Int
  pragma : BitVec 16

def nameIdentity (receiver : Option Nat) : Option Nat := receiver
def subOp (n : Metadata) : BitVec 8 := n.subOp
def frameOffset (n : Metadata) : Int := n.offset
def pragma (n : Metadata) : BitVec 16 := n.pragma
def setSubOp (n : Metadata) (value : BitVec 8) : Metadata := { n with subOp := value }
def setFrameOffset (n : Metadata) (value : Int) : Metadata := { n with offset := value }
def setPragma (n : Metadata) (value : BitVec 16) : Metadata := { n with pragma := value }

theorem nameIdentity_value (receiver : Option Nat) : nameIdentity receiver = receiver := rfl
theorem subOp_value (n : Metadata) : subOp n = n.subOp := rfl
theorem frameOffset_value (n : Metadata) : frameOffset n = n.offset := rfl
theorem pragma_value (n : Metadata) : pragma n = n.pragma := rfl

theorem setSubOp_value (n : Metadata) (value : BitVec 8) :
    setSubOp n value = ⟨value, n.offset, n.pragma⟩ := rfl

theorem setFrameOffset_value (n : Metadata) (value : Int) :
    setFrameOffset n value = ⟨n.subOp, value, n.pragma⟩ := rfl

theorem setPragma_value (n : Metadata) (value : BitVec 16) :
    setPragma n value = ⟨n.subOp, n.offset, value⟩ := rfl

end GoLean.Compiler.IRNameFields

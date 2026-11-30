import Init.Data.BitVec.Basic

namespace GoLean.Compiler.SyntaxNameMetadata

structure TypeInfo where
  typ : Nat
  value : Nat
  flags : BitVec 16

structure Metadata where
  position : Nat
  name : List Nat
  info : TypeInfo

def newName (pos : Nat) (value : List Nat) : Metadata :=
  ⟨pos, value, ⟨0,0,0⟩⟩

def nodePos (n : Metadata) : Nat := n.position
def nodeSetPos (n : Metadata) (pos : Nat) : Metadata := { n with position := pos }

def getTypeInfo (n : Metadata) : TypeInfo := n.info
def setTypeInfo (n : Metadata) (tv : TypeInfo) : Metadata := { n with info := tv }

theorem newName_initialized (pos : Nat) (value : List Nat) :
    newName pos value = ⟨pos,value,⟨0,0,0⟩⟩ := rfl

theorem nodePos_stored (n : Metadata) : nodePos n = n.position := rfl

theorem nodeSetPos_onlyPosition (n : Metadata) (pos : Nat) :
    nodeSetPos n pos = ⟨pos,n.name,n.info⟩ := rfl

theorem getTypeInfo_stored (n : Metadata) : getTypeInfo n = n.info := rfl

theorem setTypeInfo_onlyInfo (n : Metadata) (info : TypeInfo) :
    setTypeInfo n info = ⟨n.position,n.name,info⟩ := rfl

end GoLean.Compiler.SyntaxNameMetadata

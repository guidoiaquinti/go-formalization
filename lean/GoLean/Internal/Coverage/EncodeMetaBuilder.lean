import GoLean.Internal.Coverage.StringTable
import GoLean.Hash.Fnv.WideConstructors
import GoLean.Hash.Fnv.WideWrite
import GoLean.Hash.Fnv.Sum

namespace GoLean.Internal.Coverage.EncodeMeta

structure Descriptor where
  name : List Nat
  file : List Nat
  units : List (List Nat)
  literal : Bool

def h32 (x : Nat) : List Nat :=
  (List.range 4).map (fun i => (x >>> (8*i)) % 256)

def hashFuncDesc (f : Descriptor) : List Nat :=
  f.name ++ f.file ++ (f.units.flatten ++ [f.literal.toNat]).flatMap h32

def digest (data : List Nat) : List Nat :=
  let initial := GoLean.Hash.Fnv.WideConstructors.new128a
  let state := (GoLean.Hash.Fnv.WideWrite.write128a initial (data.map (BitVec.ofNat 8))).1
  GoLean.Hash.Fnv.Sum.sum128a state.1 state.2 []

def hashDescriptor (f : Descriptor) : List Nat := digest (hashFuncDesc f)

structure Builder where
  table : StringTable.Writer
  packageIDs : List Nat
  hashInput : List Nat
  functions : List (List Nat)

def newBuilder (path name modulePath : List Nat) : Option Builder := do
  if path.isEmpty then none else
    let table : StringTable.Writer := ⟨[[]], [([], 0)], true, false, List.replicate 64 0⟩
    let (table, p) := StringTable.lookup table path
    let (table, n) := StringTable.lookup table name
    let (table, m) := StringTable.lookup table modulePath
    return ⟨table, [p.getD 0,n.getD 0,m.getD 0], path ++ name ++ modulePath, []⟩

def addFunc (state : Builder) (f : Descriptor) : Builder × Nat :=
  let (table, name) := StringTable.lookup state.table f.name
  let (table, file) := StringTable.lookup table f.file
  let fields := [f.units.length, name.getD 0, file.getD 0] ++ f.units.flatten ++ [f.literal.toNat]
  let encoded := fields.flatMap (Uleb128.appendUleb128 [])
  (⟨table,state.packageIDs,state.hashInput ++ hashFuncDesc f,state.functions ++ [encoded]⟩,
    state.functions.length)

theorem h32_length (n : Nat) : (h32 n).length = 4 := by simp [h32]
theorem hashFuncDesc_empty : hashFuncDesc ⟨[], [], [], false⟩ = [0,0,0,0] := rfl
theorem hashDescriptor_empty : (hashDescriptor ⟨[], [], [], false⟩).length = 16 := by decide
theorem newBuilder_invalid (n m : List Nat) : newBuilder [] n m = none := rfl
theorem addFunc_index (state : Builder) (f : Descriptor) :
    (addFunc state f).2 = state.functions.length := rfl

end GoLean.Internal.Coverage.EncodeMeta

import GoLean.Encoding.Gob.DecodeHelpers

namespace GoLean.Encoding.Gob

inductive Scalar
  | signed | unsigned | boolean | interfaceKind | stringKind
  deriving BEq

inductive SingletonOp
  | store (scalar : Scalar)
  | ignoreUnsigned

structure SingletonEngine where
  operation : SingletonOp
  instructionCount : Nat
  field : Nat

/-- Models compilation decisions for signed, unsigned, or Boolean wire values. -/
def decoderCompileSingle (wire target : Scalar) : Except String SingletonEngine :=
  if wire == target then .ok ⟨.store wire,1,0⟩
  else if target == .interfaceKind then .error "interface"
  else .error "mismatch"

/-- These wire scalars can all be discarded by consuming one encoded unsigned integer. -/
def decoderCompileIgnoreSingle (_wire : Scalar) : SingletonEngine :=
  ⟨.ignoreUnsigned,1,0⟩

private def rawInteger (signed : Int) : Int :=
  if signed < 0 then -2*signed-1 else 2*signed

def runSingletonEngine (engine : SingletonEngine) (payload : List Nat) :
    Option (Option Int × Nat) := do
  let (value, left) ← decoderDecodeSingle payload
  let result := match engine.operation with
    | .store .signed => some value
    | .store .boolean => some (if rawInteger value == 0 then 0 else 1)
    | .store _ => some (rawInteger value)
    | .ignoreUnsigned => none
  return (result, left)

theorem decoderCompileSingle_rejectsInterface :
    decoderCompileSingle .signed .interfaceKind = .error "interface" := rfl
theorem decoderCompileIgnoreSingle_discards :
    runSingletonEngine (decoderCompileIgnoreSingle .boolean) [0,1] = some (none,0) := rfl

end GoLean.Encoding.Gob

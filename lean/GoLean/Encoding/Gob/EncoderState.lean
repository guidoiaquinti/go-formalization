import GoLean.Encoding.Gob.EncodeBuffer

namespace GoLean.Encoding.Gob

structure EncoderStatePool where
  free : List Nat
  nextId : Nat

structure EncoderSetup where
  writers : List Nat
  latchedError : Nat
  pool : EncoderStatePool

def newEncoder (root : Nat) : EncoderSetup := ⟨[root],0,⟨[],0⟩⟩

def encoderWriter (e : EncoderSetup) : Option Nat := e.writers.head?

def encoderPushWriter (e : EncoderSetup) (writer : Nat) : EncoderSetup :=
  {e with writers := writer :: e.writers}

def encoderPopWriter (e : EncoderSetup) : EncoderSetup :=
  {e with writers := e.writers.drop 1}

def encoderSetError (e : EncoderSetup) (err : Nat) : EncoderSetup :=
  if e.latchedError == 0 then {e with latchedError := err} else e

def encoderNewEncoderState (pool : EncoderStatePool) : Nat × EncoderStatePool :=
  match pool.free with
  | [] => (pool.nextId, ⟨[],pool.nextId+1⟩)
  | id :: rest => (id, ⟨rest,pool.nextId⟩)

def encoderFreeEncoderState (pool : EncoderStatePool) (id : Nat) : EncoderStatePool :=
  {pool with free := id :: pool.free}

def encoderStateUpdate (buffer : EncBuffer) (previous : Int) (field : Option Int) :
    EncBuffer × Int :=
  match field with
  | none => (buffer,previous)
  | some current => (encoderStateEncodeUint buffer (current-previous).toNat,current)

theorem newEncoder_root (root : Nat) : (newEncoder root).writers = [root] := rfl
theorem encoderWriter_head (e : EncoderSetup) (root : Nat) :
    encoderWriter {e with writers := root :: e.writers} = some root := rfl
theorem encoderPushWriter_example (e : EncoderSetup) (w : Nat) :
    (encoderPushWriter e w).writers = w :: e.writers := rfl
theorem encoderPopWriter_example (e : EncoderSetup) (w : Nat) :
    (encoderPopWriter {e with writers := w :: e.writers}).writers = e.writers := rfl
theorem encoderSetError_first :
    (encoderSetError ⟨[1],5,⟨[],0⟩⟩ 7).latchedError = 5 := rfl
theorem encoderNewEncoderState_reuse :
    (encoderNewEncoderState ⟨[2,1],3⟩).1 = 2 := rfl
theorem encoderFreeEncoderState_lifo :
    (encoderFreeEncoderState ⟨[2],3⟩ 1).free = [1,2] := rfl
theorem encoderStateUpdate_delta :
    encoderStateUpdate [9] (-1) (some 0) = ([9,1],0) := rfl

end GoLean.Encoding.Gob

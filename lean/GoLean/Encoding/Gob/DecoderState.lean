namespace GoLean.Encoding.Gob

structure DecoderPool where
  free : List Nat
  nextId : Nat

def decoderNewDecoderState (pool : DecoderPool) : Nat × DecoderPool :=
  match pool.free with
  | [] => (pool.nextId, ⟨[],pool.nextId+1⟩)
  | id :: rest => (id, ⟨rest,pool.nextId⟩)

def decoderFreeDecoderState (pool : DecoderPool) (id : Nat) : DecoderPool :=
  {pool with free := id :: pool.free}

structure TypeMessage where
  id : Int
  remaining : Nat

/-- Abstracts complete ordinary type definitions and value frames separately. -/
def decoderDecodeTypeSequence : List TypeMessage → Bool → List Nat → String
  | [], seen, defs => s!"-1:{if seen then "unexpected-eof" else "eof"}:0:{defs.length}"
  | message :: rest, _, defs =>
    if message.id < 0 then decoderDecodeTypeSequence rest true (message.id.natAbs :: defs)
    else s!"{message.id}:ok:{message.remaining}:{defs.length}"

theorem decoderNewDecoderState_reuses :
    (decoderNewDecoderState ⟨[3,2],4⟩).1 = 3 := rfl
theorem decoderFreeDecoderState_lifo :
    (decoderFreeDecoderState ⟨[2],4⟩ 3).free = [3,2] := rfl
theorem decoderDecodeTypeSequence_requiresValue :
    decoderDecodeTypeSequence [⟨-65,4⟩] false [] = "-1:unexpected-eof:0:1" := rfl

end GoLean.Encoding.Gob

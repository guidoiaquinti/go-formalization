import GoLean.Internal.Coverage.EncodeMetaBuilder

namespace GoLean.Internal.Coverage.EncodeMeta

structure WriteReply where
  count : Nat
  error : Nat

def reportWriteError (prior next : Nat) : Nat := if prior = 0 then next else prior

def wrUint32 (prior value : Nat) (reply : WriteReply) : List Nat × Nat :=
  (h32 value, reportWriteError prior (if reply.error != 0 then reply.error
    else if reply.count != 4 then 3 else 0))

def emitFunc (offset : Int) (encoded : List Nat) (reply : WriteReply) : Int × Nat :=
  if reply.error != 0 then (0, reply.error)
  else if reply.count != encoded.length then (0, 3)
  else (offset + encoded.length, 0)

def emitFuncOffsets (tableSize : Nat) (offset : Int) (functions : List (List Nat))
    (prior : Nat) (reply : Nat → WriteReply) : Int × List (List Nat) × Nat :=
  let first := 44 + tableSize + 4*functions.length
  let (_, chunks, err) := functions.zipIdx.foldl (fun (position, chunks, sticky) (encoded, index) =>
    let (data, error) := wrUint32 sticky position (reply index)
    (position + encoded.length, chunks ++ [data], error)) (first, [], prior)
  (offset + 4*functions.length, chunks, err)

theorem reportWriteError_sticky (prior next : Nat) (h : prior ≠ 0) :
    reportWriteError prior next = prior := by simp [reportWriteError, h]

theorem wrUint32_bytes (prior word : Nat) (reply : WriteReply) :
    (wrUint32 prior word reply).1 = h32 word := rfl

theorem emitFunc_success (offset : Int) (bytes : List Nat) :
    emitFunc offset bytes ⟨bytes.length, 0⟩ = (offset + bytes.length, 0) := by simp [emitFunc]

theorem emitFuncOffsets_empty (size : Nat) (offset : Int) (prior : Nat) (reply : Nat → WriteReply) :
    emitFuncOffsets size offset [] prior reply = (offset, [], prior) := by simp [emitFuncOffsets]

end GoLean.Internal.Coverage.EncodeMeta

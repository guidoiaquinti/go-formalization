import GoLean.Go.Types.CloneFunc
import GoLean.Go.Types.CloneVar

namespace GoLean.Go.Types.ReplaceRecvType

open GoLean.Go.Types.Clone (PointerView)
open GoLean.Go.Types.CloneFunc (FuncData cloneFunc)
open GoLean.Go.Types.CloneVar (VarData cloneVar)

structure Method where
  func : PointerView FuncData
  recv : Option (PointerView VarData)
  signatureShape : Nat

def replaceOne (old replacement : Nat) (method : Method) : Option Method :=
  match method.recv with
  | none => none
  | some receiver =>
    if receiver.value.typeIdentity == old then do
      let fresh ← cloneFunc (some method.func) (method.func.value.typeIdentity + 1)
      return ⟨fresh, cloneVar (some receiver) replacement, method.signatureShape⟩
    else none

def patch (old replacement : Nat) : List Method → Option (List Method)
  | [] => none
  | method :: tail =>
    let change := replaceOne old replacement method
    let rest := patch old replacement tail
    match change, rest with
    | none, none => none
    | _, _ => some (change.getD method :: rest.getD tail)

/-- Go 1.27.0, go/types/subst.go:432–457. Matching uses the actual
receiver descriptor identity, even when the replacement equals it.
A patch indicates that the methods slice has separate storage. Signature
identities are local to the observation; the other signature fields stay shared. -/
def replaceRecvType (methods : List Method) (old replacement : Nat) : Bool × List Method :=
  match patch old replacement methods with
  | none => (false, methods)
  | some result => (true, result)

theorem matched_receiver (old replacement funcID sigID recvID shape : Nat)
    (funcMetadata recvMetadata : List Int) (funcOrigin recvOrigin : Option Nat)
    (tail : List Method) :
    let method : Method := ⟨⟨some funcID, ⟨funcMetadata, sigID, funcOrigin⟩⟩,
      some ⟨some recvID, ⟨recvMetadata, old, recvOrigin⟩⟩, shape⟩
    let updated : Method := ⟨⟨some (funcID + 1),
      ⟨funcMetadata, sigID + 1, funcOrigin.orElse (fun () => some funcID)⟩⟩,
      some ⟨some (recvID + 1), ⟨recvMetadata, replacement,
        recvOrigin.orElse (fun () => some recvID)⟩⟩, shape⟩
    replaceRecvType (method :: tail) old replacement =
      (true, updated :: (replaceRecvType tail old replacement).2) := by
  cases h : patch old replacement tail <;>
    simp [replaceRecvType, patch, replaceOne, h, cloneFunc, cloneVar, GoLean.Go.Types.Clone.clone]

theorem unmatched_head (method : Method) (old replacement : Nat) (tail : List Method)
    (miss : ∀ receiver, method.recv = some receiver → receiver.value.typeIdentity ≠ old) :
    replaceRecvType (method :: tail) old replacement =
      ((replaceRecvType tail old replacement).1, method :: (replaceRecvType tail old replacement).2) := by
  have none : replaceOne old replacement method = Option.none := by
    cases h : method.recv with
    | none => simp [replaceOne, h]
    | some receiver => simp [replaceOne, h, miss receiver h]
  cases h : patch old replacement tail <;> simp [replaceRecvType, patch, h, none]

private theorem replaceOne_copied (method : Method) (old replacement : Nat) :
    (replaceOne old replacement method).isSome =
      (method.recv.any fun receiver => receiver.value.typeIdentity == old) := by
  cases h : method.recv with
  | none => simp [replaceOne, h]
  | some receiver =>
    by_cases same : receiver.value.typeIdentity = old
    · simp [replaceOne, h, same, cloneFunc, GoLean.Go.Types.Clone.clone]
    · simp [replaceOne, h, same]

theorem copies_exactly_on_match (methods : List Method) (old replacement : Nat) :
    (replaceRecvType methods old replacement).1 =
      methods.any (fun method => method.recv.any fun receiver => receiver.value.typeIdentity == old) := by
  induction methods with
  | nil => rfl
  | cons method tail ih =>
    have head := replaceOne_copied method old replacement
    cases h : replaceOne old replacement method <;>
      cases ht : patch old replacement tail <;>
      simp_all [replaceRecvType, patch]

end GoLean.Go.Types.ReplaceRecvType

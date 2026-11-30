import GoLean.Crypto.HashRegistry

namespace GoLean.Crypto.SignMessage

open GoLean.Crypto.HashRegistry (hashString)

/-- Go 1.27.0 crypto/crypto.go:274–278. -/
def hashUnavailableError (id : BitVec width) : String :=
  "crypto: requested hash function unavailable: " ++ hashString id

abbrev Bytes := List Nat

inductive Fault where
  | none
  | options
  | constructor
  | write
  | sum
  | signing
  | writeError
  | signingError
  | nilHasher
  deriving DecidableEq

structure Fixture (width : Nat) where
  messageSigner : Bool
  hash : BitVec width
  linked : Bool
  fault : Fault
  msg : Bytes
  digest : Bytes

structure Outcome where
  events : List String
  result : String
  deriving DecidableEq

private def showBytes (data : Bytes) : String :=
  String.intercalate "," (data.map toString)

private def invokeSign (callback : String) (input : Bytes) (fault : Fault) (events : List String) :
    Outcome :=
  let trace := events ++ [callback ++ ":" ++ showBytes input]
  if fault == .signing then ⟨trace, "panic:sign"⟩
  else if fault == .signingError then ⟨trace, "error:sign|77"⟩
  else ⟨trace, "signature|77"⟩

/-- Go 1.27.0 crypto/crypto.go:259–272. Each event is a callback reached
before returning or propagating a panic. The digest and signing result
are supplied by the fixture. -/
def signMessage (f : Fixture width) : Outcome :=
  if f.messageSigner then invokeSign "message" f.msg f.fault []
  else if f.fault == .options then ⟨["options"], "panic:options"⟩
  else if f.hash == 0 then invokeSign "sign" f.msg f.fault ["options"]
  else if !f.linked then ⟨["options"], "error:" ++ hashUnavailableError f.hash ++ "|"⟩
  else
    let trace := ["options", "constructor"]
    if f.fault == .constructor then ⟨trace, "panic:constructor"⟩
    else if f.fault == .nilHasher then ⟨trace, "panic:nil hasher"⟩
    else
      let trace := trace ++ ["write:" ++ showBytes f.msg]
      if f.fault == .write then ⟨trace, "panic:write"⟩
      else
        let trace := trace ++ ["sum"]
        if f.fault == .sum then ⟨trace, "panic:sum"⟩
        else invokeSign "sign" f.digest f.fault trace

theorem hashUnavailableError_unknown (id : BitVec width)
    (unknown : id.toNat = 0 ∨ 21 ≤ id.toNat) :
    hashUnavailableError id =
      "crypto: requested hash function unavailable: unknown hash value " ++ toString id.toInt := by
  unfold hashUnavailableError
  rw [GoLean.Crypto.HashRegistry.hashString_unknown id unknown]
  rw [← String.append_assoc]
  rfl

theorem signMessage_direct_shortCircuit (f : Fixture width)
    (direct : f.messageSigner = true) (fault : f.fault = .options) :
    signMessage f = ⟨["message:" ++ showBytes f.msg], "signature|77"⟩ := by
  simp [signMessage, invokeSign, direct, fault]

theorem signMessage_writeErrorContinues (f : Fixture width)
    (fallback : f.messageSigner = false) (hashes : f.hash ≠ 0)
    (linked : f.linked = true) (fault : f.fault = .writeError) :
    signMessage f =
      ⟨["options", "constructor", "write:" ++ showBytes f.msg, "sum",
        "sign:" ++ showBytes f.digest], "signature|77"⟩ := by
  simp [signMessage, invokeSign, fallback, linked, fault, beq_iff_eq]
  exact hashes

end GoLean.Crypto.SignMessage

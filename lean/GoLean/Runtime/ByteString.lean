namespace GoLean.Runtime.ByteString

-- Go 1.27.0 src/runtime/string.go:140–169, 215–242.
inductive Storage where
  | empty | staticByte | scratch | fresh | operand

structure Conversion where
  bytes : List Nat
  storage : Storage
  clearsScratch : Bool

def slicebytetostring (scratch : Bool) (bytes : List Nat) : Conversion :=
  match bytes with
  | [] => ⟨[], .empty, false⟩
  | [byte] => ⟨[byte], .staticByte, false⟩
  | _ => ⟨bytes, if scratch && bytes.length ≤ 32 then .scratch else .fresh, false⟩

def slicebytetostringtmp (bytes : List Nat) : Conversion :=
  ⟨bytes, if bytes.isEmpty then .empty else .operand, false⟩

def stringtoslicebyte (scratch : Bool) (bytes : List Nat) : Conversion :=
  let useScratch := scratch && bytes.length ≤ 32
  ⟨bytes, if useScratch then .scratch else if bytes.isEmpty then .empty else .fresh, useScratch⟩

theorem slicebytetostring_single (scratch : Bool) (byte : Nat) :
    (slicebytetostring scratch [byte]).storage = .staticByte := rfl

theorem slicebytetostringtmp_nonempty (byte : Nat) (tail : List Nat) :
    (slicebytetostringtmp (byte :: tail)).storage = .operand := rfl

theorem stringtoslicebyte_emptyScratch :
    stringtoslicebyte true [] = ⟨[], .scratch, true⟩ := rfl

end GoLean.Runtime.ByteString

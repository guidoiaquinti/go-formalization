namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:44. -/
def structuralErrorError (msg : String) : String := "asn1: structure error: " ++ msg

/-- Go 1.27.0 asn1.go:51. -/
def syntaxErrorError (msg : String) : String := "asn1: syntax error: " ++ msg

/-- Go 1.27.0 asn1.go:1159–1168. The name is the reflected type string. -/
def invalidUnmarshalErrorError (ty : Option (Bool × String)) : String :=
  match ty with
  | none => "asn1: Unmarshal recipient value is nil"
  | some (pointer, name) =>
    (if pointer then "asn1: Unmarshal recipient value is nil "
     else "asn1: Unmarshal recipient value is non-pointer ") ++ name

/-- Go 1.27.0 asn1.go:1047–1054. The Kind values 2 through 6 are signed integers. -/
def canHaveDefaultValue (kind : Nat) : Bool := 2 ≤ kind && kind ≤ 6

structure ReflectedType where
  special : Nat
  kind : Nat
  elemKind : Nat
  name : String

/-- Go 1.27.0 common.go:151–185. IDs 1–6 identify the six exact special
types. Kind and element kind are the pinned reflect.Kind discriminants. -/
def getUniversalType (ty : ReflectedType) : Bool × Int × Bool × Bool :=
  match ty.special with
  | 1 => (true,-1,false,true)
  | 2 => (false,6,false,true)
  | 3 => (false,3,false,true)
  | 4 => (false,23,false,true)
  | 5 => (false,10,false,true)
  | 6 => (false,2,false,true)
  | _ =>
    if ty.kind = 1 then (false,1,false,true)
    else if canHaveDefaultValue ty.kind then (false,2,false,true)
    else if ty.kind = 25 then (false,16,true,true)
    else if ty.kind = 23 then
      if ty.elemKind = 8 then (false,4,false,true)
      else if ty.name.endsWith "SET" then (false,17,true,true)
      else (false,16,true,true)
    else if ty.kind = 24 then (false,19,false,true)
    else (false,0,false,false)

theorem structuralErrorError_empty : structuralErrorError "" = "asn1: structure error: " := rfl
theorem syntaxErrorError_empty : syntaxErrorError "" = "asn1: syntax error: " := rfl
theorem invalidUnmarshalErrorError_nil :
    invalidUnmarshalErrorError none = "asn1: Unmarshal recipient value is nil" := rfl
theorem canHaveDefaultValue_outside (kind : Nat) (h : 6 < kind) :
    canHaveDefaultValue kind = false := by simp [canHaveDefaultValue, Nat.not_le.mpr h]
theorem getUniversalType_bytesBeforeSET :
    getUniversalType ⟨0,23,8,"OctetsSET"⟩ = (false,4,false,true) := rfl

end GoLean.Encoding.ASN1

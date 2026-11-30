import Init.Data.BitVec.Lemmas

namespace GoLean.Go.Types.BasicPredicates

inductive Tag where
  | basic
  | named
  | parameter
  | other
  deriving DecidableEq

inductive Underlying where
  | panics
  | basic (bits : BitVec 8)
  | interface
  | other

/-- The dynamic and unaliased tags differ for alias inputs. A nonnil direct
    Basic contributes its own flags. Underlying records the delegated call. -/
structure View where
  directBasic : Option (BitVec 8)
  unaliased : Tag
  terminalIdentity : Nat
  underlying : Underlying

/-- Token 1 denotes the specific predeclared Typ[Invalid] object. -/
def isValid (t : View) : Bool := t.terminalIdentity != 1

def isBasic (t : View) (mask : BitVec 8) : Option Bool :=
  match t.underlying with
  | .panics => none
  | .basic info => some (info &&& mask != 0)
  | _ => some false

def isBoolean (t : View) := isBasic t 1
def isInteger (t : View) := isBasic t 2
def isUnsigned (t : View) := isBasic t 4
def isFloat (t : View) := isBasic t 8
def isComplex (t : View) := isBasic t 16
def isNumeric (t : View) := isBasic t 26
def isString (t : View) := isBasic t 32
def isIntegerOrFloat (t : View) := isBasic t 10
def isConstType (t : View) := isBasic t 59

def hasName (t : View) : Bool := t.unaliased != .other
def isTypeLit (t : View) : Bool := t.unaliased != .named && t.unaliased != .parameter

def isTyped (t : View) : Bool :=
  match t.directBasic with
  | none => true
  | some bits => bits &&& 64 == 0

def isUntyped (t : View) : Bool := !isTyped t

def isUntypedNumeric (t : View) : Bool :=
  match t.directBasic with
  | none => false
  | some bits => bits &&& 64 != 0 && bits &&& 26 != 0

def isInterface (t : View) : Option Bool :=
  match t.underlying with
  | .panics => none
  | .interface => some true
  | _ => some false

def isTypeParam (t : View) : Bool := t.unaliased == .parameter

def isNonTypeParamInterface (t : View) : Option Bool :=
  if isTypeParam t then some false else isInterface t

theorem isValid_identity (flags : Option (BitVec 8)) (tag : Tag) (u : Underlying) :
    isValid ⟨flags, tag, 1, u⟩ = false := rfl

theorem isBasic_flags (t : View) (bits mask : BitVec 8) (h : t.underlying = .basic bits) :
    isBasic t mask = some (bits &&& mask != 0) := by simp [isBasic, h]

theorem isBasic_nonbasic (t : View) (mask : BitVec 8) (h : t.underlying = .interface) :
    isBasic t mask = some false := by simp [isBasic, h]

theorem isBoolean_mask (t : View) : isBoolean t = isBasic t 1 := rfl
theorem isInteger_mask (t : View) : isInteger t = isBasic t 2 := rfl
theorem isUnsigned_mask (t : View) : isUnsigned t = isBasic t 4 := rfl
theorem isFloat_mask (t : View) : isFloat t = isBasic t 8 := rfl
theorem isComplex_mask (t : View) : isComplex t = isBasic t 16 := rfl
theorem isNumeric_mask (t : View) : isNumeric t = isBasic t 26 := rfl
theorem isString_mask (t : View) : isString t = isBasic t 32 := rfl
theorem isIntegerOrFloat_mask (t : View) : isIntegerOrFloat t = isBasic t 10 := rfl
theorem isConstType_mask (t : View) : isConstType t = isBasic t 59 := rfl

theorem hasName_named (flags : Option (BitVec 8)) (identity : Nat) (u : Underlying) :
    hasName ⟨flags, .named, identity, u⟩ = true := rfl

theorem isTypeLit_parameter (flags : Option (BitVec 8)) (identity : Nat) (u : Underlying) :
    isTypeLit ⟨flags, .parameter, identity, u⟩ = false := rfl

theorem isTyped_nondirect (tag : Tag) (identity : Nat) (u : Underlying) :
    isTyped ⟨none, tag, identity, u⟩ = true := rfl

theorem isUntyped_complement (t : View) : isUntyped t = !isTyped t := rfl

theorem isUntypedNumeric_flags (bits : BitVec 8) (tag : Tag) (identity : Nat) (u : Underlying) :
    isUntypedNumeric ⟨some bits, tag, identity, u⟩ = (bits &&& 64 != 0 && bits &&& 26 != 0) := rfl

theorem isInterface_underlying (t : View) (h : t.underlying = .interface) :
    isInterface t = some true := by simp [isInterface, h]

theorem isTypeParam_tag (flags : Option (BitVec 8)) (identity : Nat) (u : Underlying) :
    isTypeParam ⟨flags, .parameter, identity, u⟩ = true := rfl

theorem isNonTypeParamInterface_guard (t : View) (h : isTypeParam t = true) :
    isNonTypeParamInterface t = some false := by simp [isNonTypeParamInterface, h]

end GoLean.Go.Types.BasicPredicates

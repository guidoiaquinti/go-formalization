namespace GoLean.Go.Constant

/-- Payload tokens retain identity through dispatch without evaluating scalar values. -/
inductive ComponentKind where
  | int64 | bigInt | rat | float | bool | string
  deriving BEq

inductive ComponentValue where
  | unknown
  | absent
  | scalar (kind : ComponentKind) (id : Int)
  | complex (re im : ComponentValue)
  deriving BEq

def componentZero : ComponentValue := .scalar .int64 0

def componentOrder : ComponentValue → Int
  | .absent => -1
  | .unknown => 0
  | .scalar .bool _ | .scalar .string _ => 1
  | .scalar .int64 _ => 2
  | .scalar .bigInt _ => 3
  | .scalar .rat _ => 4
  | .scalar .float _ => 5
  | .complex .. => 6

/-- Checking the real operand first preserves Go's nil and Unknown short circuit. -/
def makeComplexValue (re im : ComponentValue) : Option ComponentValue :=
  match re, im with
  | .absent, _ => none
  | .unknown, _ => some .unknown
  | _, .absent => none
  | _, .unknown => some .unknown
  | re, im => some (.complex re im)

def makeImagValue : ComponentValue → Option ComponentValue
  | .unknown => some .unknown
  | x@(.scalar .int64 _) | x@(.scalar .bigInt _) | x@(.scalar .rat _) | x@(.scalar .float _) =>
    makeComplexValue componentZero x
  | _ => none

def realValue : ComponentValue → Option ComponentValue
  | .complex re _ => some re
  | .unknown => some .unknown
  | x@(.scalar .int64 _) | x@(.scalar .bigInt _) | x@(.scalar .rat _) | x@(.scalar .float _) => some x
  | _ => none

def imagValue : ComponentValue → Option ComponentValue
  | .complex _ im => some im
  | .unknown => some .unknown
  | .scalar .int64 _ | .scalar .bigInt _ | .scalar .rat _ | .scalar .float _ => some componentZero
  | _ => none

def toComplexValue : ComponentValue → ComponentValue
  | x@(.scalar .int64 _) | x@(.scalar .bigInt _) | x@(.scalar .rat _) | x@(.scalar .float _) =>
    .complex x componentZero
  | x@(.complex ..) => x
  | _ => .unknown

theorem componentOrder_absent : componentOrder .absent = -1 := rfl
theorem makeComplexValue_shortCircuit : makeComplexValue .unknown .absent = some .unknown := rfl
theorem makeImagValue_preserves (id : Int) :
    makeImagValue (.scalar .rat id) = some (.complex componentZero (.scalar .rat id)) := rfl
theorem realValue_complex (re im : ComponentValue) : realValue (.complex re im) = some re := rfl
theorem imagValue_complex (re im : ComponentValue) : imagValue (.complex re im) = some im := rfl
theorem toComplexValue_preserves (id : Int) :
    toComplexValue (.scalar .float id) = .complex (.scalar .float id) componentZero := rfl

end GoLean.Go.Constant

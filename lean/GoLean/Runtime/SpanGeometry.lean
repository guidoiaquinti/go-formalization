namespace GoLean.Runtime.SpanGeometry

structure Span where
  startAddress : UInt64
  elementSize : UInt64
  divisionMultiplier : UInt32

def base (s : Span) : UInt64 := s.startAddress

def divideByElemSize (s : Span) (n : UInt64) : UInt64 :=
  (n * s.divisionMultiplier.toNat.toUInt64) >>> (32 : UInt64)

def objIndex (s : Span) (pointer : UInt64) : UInt64 :=
  divideByElemSize s (pointer - base s)

def objBase (s : Span) (pointer : UInt64) : UInt64 :=
  base s + objIndex s pointer * s.elementSize

def makeSpanClass (size : UInt8) (noScan : Bool) : UInt8 :=
  (size <<< (1 : UInt8)) ||| (if noScan then 1 else 0)

def sizeclass (raw : UInt8) : UInt8 := raw >>> (1 : UInt8)

def noscan (raw : UInt8) : Bool := raw &&& 1 != 0

theorem base_value (p e : UInt64) (m : UInt32) : base ⟨p,e,m⟩ = p := rfl
theorem divideByElemSize_floor : divideByElemSize ⟨0,8,0x20000000⟩ 63 = 7 := rfl
theorem objIndex_uses_relative_address : objIndex ⟨16,8,0x20000000⟩ 31 = 1 := rfl
theorem objBase_uses_element_size : objBase ⟨16,8,0x20000000⟩ 31 = 24 := rfl
theorem makeSpanClass_wrap : makeSpanClass 128 true = 1 := rfl
theorem sizeclass_top_bit : sizeclass 255 = 127 := rfl
theorem noscan_low_bit : noscan 254 = false := rfl

end GoLean.Runtime.SpanGeometry

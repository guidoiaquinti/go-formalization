namespace GoLean.Compiler.ABIMetadata

structure Config where
  intRegs : Int
  floatRegs : Int
  locals : Int
  which : Nat
  deriving DecidableEq

structure ResultInfo where
  config : Config
  identity : Nat
  inRegs : Int
  outRegs : Int
  spillOffset : Int
  spillSize : Int

def newABIConfig (intRegs floatRegs locals : Int) (which : Nat) : Config :=
  ⟨intRegs, floatRegs, locals, which % 256⟩

def configWhich (c : Config) : Nat := c.which
def localsOffset (c : Config) : Int := c.locals
def floatIndexFor (c : Config) (r : Nat) : Int := Int.ofNat r - c.intRegs
def resultConfig (r : ResultInfo) : Nat := r.identity
def inRegistersUsed (r : ResultInfo) : Int := r.inRegs
def outRegistersUsed (r : ResultInfo) : Int := r.outRegs
def spillAreaOffset (r : ResultInfo) : Int := r.spillOffset
def spillAreaSize (r : ResultInfo) : Int := r.spillSize
def argWidth (r : ResultInfo) : Int := r.spillSize + r.spillOffset - r.config.locals

def frameOffset (r : ResultInfo) (offset : Int) (inRegisters : Bool) : Int :=
  offset + (if inRegisters then r.spillOffset else 0) - r.config.locals

def alignTo (offset : Int) (alignment : Nat) : Int :=
  if alignment == 0 then offset else offset + (-offset) % Int.ofNat alignment

private def c := newABIConfig 8 7 16 2
private def r : ResultInfo := ⟨c, 11, 5, 4, 24, 32⟩

theorem newABIConfig_fields : newABIConfig 3 4 8 1 = ⟨3, 4, 8, 1⟩ := rfl
theorem configWhich_number : configWhich c = 2 := rfl
theorem localsOffset_offset : localsOffset c = 16 := rfl
theorem floatIndexFor_integer : floatIndexFor c 5 = -3 := rfl
theorem resultConfig_identity : resultConfig r = 11 := rfl
theorem inRegistersUsed_count : inRegistersUsed r = 5 := rfl
theorem outRegistersUsed_count : outRegistersUsed r = 4 := rfl
theorem spillAreaOffset_offset : spillAreaOffset r = 24 := rfl
theorem spillAreaSize_size : spillAreaSize r = 32 := rfl
theorem argWidth_adjusted : argWidth r = 40 := rfl
theorem frameOffset_spilled : frameOffset r 8 true = 16 := rfl
theorem alignTo_roundUp : alignTo (-7) 4 = -4 := rfl

end GoLean.Compiler.ABIMetadata

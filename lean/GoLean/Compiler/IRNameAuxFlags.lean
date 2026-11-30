import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRNameAuxFlags

def readReadonly (flags : BitVec 16) : Bool :=
  (flags &&& 1) != 0

def writeReadonly (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 1 else flags &&& 65534

theorem readReadonly_mask (flags : BitVec 16) :
    readReadonly flags = ((flags &&& 1) != 0) := rfl

theorem writeReadonly_mask (flags : BitVec 16) (b : Bool) :
    writeReadonly flags b = (if b then flags ||| 1 else flags &&& 65534) := rfl

def readNeedzero (flags : BitVec 16) : Bool :=
  (flags &&& 4) != 0

def writeNeedzero (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 4 else flags &&& 65531

theorem readNeedzero_mask (flags : BitVec 16) :
    readNeedzero flags = ((flags &&& 4) != 0) := rfl

theorem writeNeedzero_mask (flags : BitVec 16) (b : Bool) :
    writeNeedzero flags b = (if b then flags ||| 4 else flags &&& 65531) := rfl

def readIsOutputParamHeapAddr (flags : BitVec 16) : Bool :=
  (flags &&& 64) != 0

def writeIsOutputParamHeapAddr (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 64 else flags &&& 65471

theorem readIsOutputParamHeapAddr_mask (flags : BitVec 16) :
    readIsOutputParamHeapAddr flags = ((flags &&& 64) != 0) := rfl

theorem writeIsOutputParamHeapAddr_mask (flags : BitVec 16) (b : Bool) :
    writeIsOutputParamHeapAddr flags b = (if b then flags ||| 64 else flags &&& 65471) := rfl

def readIsOutputParamInRegisters (flags : BitVec 16) : Bool :=
  (flags &&& 128) != 0

def writeIsOutputParamInRegisters (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 128 else flags &&& 65407

theorem readIsOutputParamInRegisters_mask (flags : BitVec 16) :
    readIsOutputParamInRegisters flags = ((flags &&& 128) != 0) := rfl

theorem writeIsOutputParamInRegisters_mask (flags : BitVec 16) (b : Bool) :
    writeIsOutputParamInRegisters flags b = (if b then flags ||| 128 else flags &&& 65407) := rfl

def readOpenDeferSlot (flags : BitVec 16) : Bool :=
  (flags &&& 2048) != 0

def writeOpenDeferSlot (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 2048 else flags &&& 63487

theorem readOpenDeferSlot_mask (flags : BitVec 16) :
    readOpenDeferSlot flags = ((flags &&& 2048) != 0) := rfl

theorem writeOpenDeferSlot_mask (flags : BitVec 16) (b : Bool) :
    writeOpenDeferSlot flags b = (if b then flags ||| 2048 else flags &&& 63487) := rfl

def readLibfuzzer8BitCounter (flags : BitVec 16) : Bool :=
  (flags &&& 4096) != 0

def writeLibfuzzer8BitCounter (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 4096 else flags &&& 61439

theorem readLibfuzzer8BitCounter_mask (flags : BitVec 16) :
    readLibfuzzer8BitCounter flags = ((flags &&& 4096) != 0) := rfl

theorem writeLibfuzzer8BitCounter_mask (flags : BitVec 16) (b : Bool) :
    writeLibfuzzer8BitCounter flags b = (if b then flags ||| 4096 else flags &&& 61439) := rfl

def readAlias (flags : BitVec 16) : Bool :=
  (flags &&& 16384) != 0

def writeAlias (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 16384 else flags &&& 49151

theorem readAlias_mask (flags : BitVec 16) :
    readAlias flags = ((flags &&& 16384) != 0) := rfl

theorem writeAlias_mask (flags : BitVec 16) (b : Bool) :
    writeAlias flags b = (if b then flags ||| 16384 else flags &&& 49151) := rfl

end GoLean.Compiler.IRNameAuxFlags

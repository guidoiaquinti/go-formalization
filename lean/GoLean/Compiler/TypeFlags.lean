import Init.Data.BitVec.Basic

namespace GoLean.Compiler.TypeFlags

def readNotInHeap (flags : BitVec 8) : Bool :=
  (flags &&& 1) != 0

def writeNotInHeap (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 1 else flags &&& 254

theorem readNotInHeap_mask (flags : BitVec 8) :
    readNotInHeap flags = ((flags &&& 1) != 0) := rfl

theorem writeNotInHeap_mask (flags : BitVec 8) (b : Bool) :
    writeNotInHeap flags b = (if b then flags ||| 1 else flags &&& 254) := rfl

def readNoalg (flags : BitVec 8) : Bool :=
  (flags &&& 2) != 0

def writeNoalg (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 2 else flags &&& 253

theorem readNoalg_mask (flags : BitVec 8) :
    readNoalg flags = ((flags &&& 2) != 0) := rfl

theorem writeNoalg_mask (flags : BitVec 8) (b : Bool) :
    writeNoalg flags b = (if b then flags ||| 2 else flags &&& 253) := rfl

def readDeferwidth (flags : BitVec 8) : Bool :=
  (flags &&& 4) != 0

def writeDeferwidth (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 4 else flags &&& 251

theorem readDeferwidth_mask (flags : BitVec 8) :
    readDeferwidth flags = ((flags &&& 4) != 0) := rfl

theorem writeDeferwidth_mask (flags : BitVec 8) (b : Bool) :
    writeDeferwidth flags b = (if b then flags ||| 4 else flags &&& 251) := rfl

def readRecur (flags : BitVec 8) : Bool :=
  (flags &&& 8) != 0

def writeRecur (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 8 else flags &&& 247

theorem readRecur_mask (flags : BitVec 8) :
    readRecur flags = ((flags &&& 8) != 0) := rfl

theorem writeRecur_mask (flags : BitVec 8) (b : Bool) :
    writeRecur flags b = (if b then flags ||| 8 else flags &&& 247) := rfl

def readIsShape (flags : BitVec 8) : Bool :=
  (flags &&& 16) != 0

def writeIsShape (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 16 else flags &&& 239

theorem readIsShape_mask (flags : BitVec 8) :
    readIsShape flags = ((flags &&& 16) != 0) := rfl

theorem writeIsShape_mask (flags : BitVec 8) (b : Bool) :
    writeIsShape flags b = (if b then flags ||| 16 else flags &&& 239) := rfl

def readHasShape (flags : BitVec 8) : Bool :=
  (flags &&& 32) != 0

def writeHasShape (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 32 else flags &&& 223

theorem readHasShape_mask (flags : BitVec 8) :
    readHasShape flags = ((flags &&& 32) != 0) := rfl

theorem writeHasShape_mask (flags : BitVec 8) (b : Bool) :
    writeHasShape flags b = (if b then flags ||| 32 else flags &&& 223) := rfl

def readIsFullyInstantiated (flags : BitVec 8) : Bool :=
  (flags &&& 64) != 0

def writeIsFullyInstantiated (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 64 else flags &&& 191

theorem readIsFullyInstantiated_mask (flags : BitVec 8) :
    readIsFullyInstantiated flags = ((flags &&& 64) != 0) := rfl

theorem writeIsFullyInstantiated_mask (flags : BitVec 8) (b : Bool) :
    writeIsFullyInstantiated flags b = (if b then flags ||| 64 else flags &&& 191) := rfl

end GoLean.Compiler.TypeFlags

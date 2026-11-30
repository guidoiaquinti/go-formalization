import Init.Data.BitVec.Basic

namespace GoLean.Compiler.SymFlags

def readOnExportList (flags : BitVec 8) : Bool :=
  (flags &&& 1) != 0

def writeOnExportList (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 1 else flags &&& 254

theorem readOnExportList_mask (flags : BitVec 8) :
    readOnExportList flags = ((flags &&& 1) != 0) := rfl

theorem writeOnExportList_mask (flags : BitVec 8) (b : Bool) :
    writeOnExportList flags b = (if b then flags ||| 1 else flags &&& 254) := rfl

def readUniq (flags : BitVec 8) : Bool :=
  (flags &&& 2) != 0

def writeUniq (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 2 else flags &&& 253

theorem readUniq_mask (flags : BitVec 8) :
    readUniq flags = ((flags &&& 2) != 0) := rfl

theorem writeUniq_mask (flags : BitVec 8) (b : Bool) :
    writeUniq flags b = (if b then flags ||| 2 else flags &&& 253) := rfl

def readSiggen (flags : BitVec 8) : Bool :=
  (flags &&& 4) != 0

def writeSiggen (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 4 else flags &&& 251

theorem readSiggen_mask (flags : BitVec 8) :
    readSiggen flags = ((flags &&& 4) != 0) := rfl

theorem writeSiggen_mask (flags : BitVec 8) (b : Bool) :
    writeSiggen flags b = (if b then flags ||| 4 else flags &&& 251) := rfl

def readAsm (flags : BitVec 8) : Bool :=
  (flags &&& 8) != 0

def writeAsm (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 8 else flags &&& 247

theorem readAsm_mask (flags : BitVec 8) :
    readAsm flags = ((flags &&& 8) != 0) := rfl

theorem writeAsm_mask (flags : BitVec 8) (b : Bool) :
    writeAsm flags b = (if b then flags ||| 8 else flags &&& 247) := rfl

def readFunc (flags : BitVec 8) : Bool :=
  (flags &&& 16) != 0

def writeFunc (flags : BitVec 8) (b : Bool) : BitVec 8 :=
  if b then flags ||| 16 else flags &&& 239

theorem readFunc_mask (flags : BitVec 8) :
    readFunc flags = ((flags &&& 16) != 0) := rfl

theorem writeFunc_mask (flags : BitVec 8) (b : Bool) :
    writeFunc flags b = (if b then flags ||| 16 else flags &&& 239) := rfl

end GoLean.Compiler.SymFlags

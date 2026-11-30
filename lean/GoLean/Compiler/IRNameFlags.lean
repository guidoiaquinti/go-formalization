import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRNameFlags

def readAutoTemp (flags : BitVec 16) : Bool :=
  (flags &&& 8) != 0

def writeAutoTemp (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 8 else flags &&& 65527

theorem readAutoTemp_mask (flags : BitVec 16) :
    readAutoTemp flags = ((flags &&& 8) != 0) := rfl

theorem writeAutoTemp_mask (flags : BitVec 16) (b : Bool) :
    writeAutoTemp flags b = (if b then flags ||| 8 else flags &&& 65527) := rfl

def readUsed (flags : BitVec 16) : Bool :=
  (flags &&& 16) != 0

def writeUsed (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 16 else flags &&& 65519

theorem readUsed_mask (flags : BitVec 16) :
    readUsed flags = ((flags &&& 16) != 0) := rfl

theorem writeUsed_mask (flags : BitVec 16) (b : Bool) :
    writeUsed flags b = (if b then flags ||| 16 else flags &&& 65519) := rfl

def readIsClosureVar (flags : BitVec 16) : Bool :=
  (flags &&& 32) != 0

def writeIsClosureVar (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 32 else flags &&& 65503

theorem readIsClosureVar_mask (flags : BitVec 16) :
    readIsClosureVar flags = ((flags &&& 32) != 0) := rfl

theorem writeIsClosureVar_mask (flags : BitVec 16) (b : Bool) :
    writeIsClosureVar flags b = (if b then flags ||| 32 else flags &&& 65503) := rfl

def readAddrtaken (flags : BitVec 16) : Bool :=
  (flags &&& 256) != 0

def writeAddrtaken (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 256 else flags &&& 65279

theorem readAddrtaken_mask (flags : BitVec 16) :
    readAddrtaken flags = ((flags &&& 256) != 0) := rfl

theorem writeAddrtaken_mask (flags : BitVec 16) (b : Bool) :
    writeAddrtaken flags b = (if b then flags ||| 256 else flags &&& 65279) := rfl

def readInlFormal (flags : BitVec 16) : Bool :=
  (flags &&& 512) != 0

def writeInlFormal (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 512 else flags &&& 65023

theorem readInlFormal_mask (flags : BitVec 16) :
    readInlFormal flags = ((flags &&& 512) != 0) := rfl

theorem writeInlFormal_mask (flags : BitVec 16) (b : Bool) :
    writeInlFormal flags b = (if b then flags ||| 512 else flags &&& 65023) := rfl

def readInlLocal (flags : BitVec 16) : Bool :=
  (flags &&& 1024) != 0

def writeInlLocal (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 1024 else flags &&& 64511

theorem readInlLocal_mask (flags : BitVec 16) :
    readInlLocal flags = ((flags &&& 1024) != 0) := rfl

theorem writeInlLocal_mask (flags : BitVec 16) (b : Bool) :
    writeInlLocal flags b = (if b then flags ||| 1024 else flags &&& 64511) := rfl

def readCoverageAuxVar (flags : BitVec 16) : Bool :=
  (flags &&& 8192) != 0

def writeCoverageAuxVar (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 8192 else flags &&& 57343

theorem readCoverageAuxVar_mask (flags : BitVec 16) :
    readCoverageAuxVar flags = ((flags &&& 8192) != 0) := rfl

theorem writeCoverageAuxVar_mask (flags : BitVec 16) (b : Bool) :
    writeCoverageAuxVar flags b = (if b then flags ||| 8192 else flags &&& 57343) := rfl

def readNonMergeable (flags : BitVec 16) : Bool :=
  (flags &&& 32768) != 0

def writeNonMergeable (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 32768 else flags &&& 32767

theorem readNonMergeable_mask (flags : BitVec 16) :
    readNonMergeable flags = ((flags &&& 32768) != 0) := rfl

theorem writeNonMergeable_mask (flags : BitVec 16) (b : Bool) :
    writeNonMergeable flags b = (if b then flags ||| 32768 else flags &&& 32767) := rfl

end GoLean.Compiler.IRNameFlags

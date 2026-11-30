import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRFuncFlagSetters

def setDupok (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 1 else flags &&& 65534

theorem setDupok_mask (flags : BitVec 16) (b : Bool) :
    setDupok flags b = (if b then flags ||| 1 else flags &&& 65534) := rfl

def setWrapper (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 2 else flags &&& 65533

theorem setWrapper_mask (flags : BitVec 16) (b : Bool) :
    setWrapper flags b = (if b then flags ||| 2 else flags &&& 65533) := rfl

def setABIWrapper (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 4 else flags &&& 65531

theorem setABIWrapper_mask (flags : BitVec 16) (b : Bool) :
    setABIWrapper flags b = (if b then flags ||| 4 else flags &&& 65531) := rfl

def setNeedctxt (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 8 else flags &&& 65527

theorem setNeedctxt_mask (flags : BitVec 16) (b : Bool) :
    setNeedctxt flags b = (if b then flags ||| 8 else flags &&& 65527) := rfl

def setHasDefer (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 16 else flags &&& 65519

theorem setHasDefer_mask (flags : BitVec 16) (b : Bool) :
    setHasDefer flags b = (if b then flags ||| 16 else flags &&& 65519) := rfl

def setInlinabilityChecked (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 64 else flags &&& 65471

theorem setInlinabilityChecked_mask (flags : BitVec 16) (b : Bool) :
    setInlinabilityChecked flags b = (if b then flags ||| 64 else flags &&& 65471) := rfl

def setNeverReturns (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 128 else flags &&& 65407

theorem setNeverReturns_mask (flags : BitVec 16) (b : Bool) :
    setNeverReturns flags b = (if b then flags ||| 128 else flags &&& 65407) := rfl

def setOpenCodedDeferDisallowed (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 256 else flags &&& 65279

theorem setOpenCodedDeferDisallowed_mask (flags : BitVec 16) (b : Bool) :
    setOpenCodedDeferDisallowed flags b = (if b then flags ||| 256 else flags &&& 65279) := rfl

def setClosureResultsLost (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 512 else flags &&& 65023

theorem setClosureResultsLost_mask (flags : BitVec 16) (b : Bool) :
    setClosureResultsLost flags b = (if b then flags ||| 512 else flags &&& 65023) := rfl

def setIsPackageInit (flags : BitVec 16) (b : Bool) : BitVec 16 :=
  if b then flags ||| 1024 else flags &&& 64511

theorem setIsPackageInit_mask (flags : BitVec 16) (b : Bool) :
    setIsPackageInit flags b = (if b then flags ||| 1024 else flags &&& 64511) := rfl

end GoLean.Compiler.IRFuncFlagSetters

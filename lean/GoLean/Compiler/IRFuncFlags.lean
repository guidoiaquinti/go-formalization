import Init.Data.BitVec.Basic

namespace GoLean.Compiler.IRFuncFlags

def readDupok (flags : BitVec 16) : Bool := flags.toNat.testBit 0
def readWrapper (flags : BitVec 16) : Bool := flags.toNat.testBit 1
def readABIWrapper (flags : BitVec 16) : Bool := flags.toNat.testBit 2
def readNeedctxt (flags : BitVec 16) : Bool := flags.toNat.testBit 3
def readHasDefer (flags : BitVec 16) : Bool := flags.toNat.testBit 4
def readInlinabilityChecked (flags : BitVec 16) : Bool := flags.toNat.testBit 6
def readNeverReturns (flags : BitVec 16) : Bool := flags.toNat.testBit 7
def readOpenCodedDeferDisallowed (flags : BitVec 16) : Bool := flags.toNat.testBit 8
def readClosureResultsLost (flags : BitVec 16) : Bool := flags.toNat.testBit 9
def readIsPackageInit (flags : BitVec 16) : Bool := flags.toNat.testBit 10

theorem readDupok_bit (flags : BitVec 16) :
    readDupok flags = flags.toNat.testBit 0 := rfl

theorem readWrapper_bit (flags : BitVec 16) :
    readWrapper flags = flags.toNat.testBit 1 := rfl

theorem readABIWrapper_bit (flags : BitVec 16) :
    readABIWrapper flags = flags.toNat.testBit 2 := rfl

theorem readNeedctxt_bit (flags : BitVec 16) :
    readNeedctxt flags = flags.toNat.testBit 3 := rfl

theorem readHasDefer_bit (flags : BitVec 16) :
    readHasDefer flags = flags.toNat.testBit 4 := rfl

theorem readInlinabilityChecked_bit (flags : BitVec 16) :
    readInlinabilityChecked flags = flags.toNat.testBit 6 := rfl

theorem readNeverReturns_bit (flags : BitVec 16) :
    readNeverReturns flags = flags.toNat.testBit 7 := rfl

theorem readOpenCodedDeferDisallowed_bit (flags : BitVec 16) :
    readOpenCodedDeferDisallowed flags = flags.toNat.testBit 8 := rfl

theorem readClosureResultsLost_bit (flags : BitVec 16) :
    readClosureResultsLost flags = flags.toNat.testBit 9 := rfl

theorem readIsPackageInit_bit (flags : BitVec 16) :
    readIsPackageInit flags = flags.toNat.testBit 10 := rfl

end GoLean.Compiler.IRFuncFlags

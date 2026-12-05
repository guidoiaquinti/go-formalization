import Init.Data.BitVec.Basic

namespace GoLean.Runtime.PrintString

/-- Raw bytes emitted by runtime.printstring when the output buffer fits. -/
def printstring (value : List (BitVec 8)) : List (BitVec 8) := value

theorem printstring_preserves_bytes (value : List (BitVec 8)) :
    printstring value = value := rfl

end GoLean.Runtime.PrintString

namespace GoLean.Archive.Zip

inductive InitReceipt where
  | ok | insecure | format | readFailure
  deriving DecidableEq

def InitReceipt.code : InitReceipt → Nat
  | .ok => 0
  | .insecure => 1
  | .format => 2
  | .readFailure => 3

private def readerInitReceipt (receipt : InitReceipt) : Bool × Nat :=
  (receipt == .ok || receipt == .insecure, receipt.code)

/-- The initialization receipt is supplied by Reader.init. -/
def newReader (size : Int) (receipt : InitReceipt) : Bool × Nat :=
  if size < 0 then (false, 4) else readerInitReceipt receipt

/-- A failed open or stat returns no reader. Only successful or insecure
    initialization leaves the opened file attached to the reader. -/
def openReader (opened stated : Bool) (receipt : InitReceipt) : Bool × Nat :=
  if !opened then (false, 5) else if !stated then (false, 6) else readerInitReceipt receipt

/-- Observe the result of delegating Close to the embedded file. -/
def readCloserClose (error : Nat) : Nat := error

theorem newReader_negative (size : Int) (h : size < 0) (receipt : InitReceipt) :
    newReader size receipt = (false, 4) := by simp [newReader, h]

theorem openReader_retainsInsecure : openReader true true .insecure = (true, 1) := rfl

theorem readCloserClose_forwards (error : Nat) : readCloserClose error = error := rfl

end GoLean.Archive.Zip

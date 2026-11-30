namespace GoLean.Archive.Zip

/-- One callback from a walk over an initialized file system.
    The stored error fields represent the delegated outcomes. -/
structure AddFSEntry where
  name : String
  directory : Bool
  regular : Bool
  walkError : Nat
  infoError : Nat
  createError : Nat
  openError : Nat
  copyError : Nat

structure AddFSReceipt where
  headers : List String := []
  opened : List String := []
  closed : List String := []
  error : Nat := 0

private def visit : List AddFSEntry → AddFSReceipt → AddFSReceipt
  | [], receipt => receipt
  | entry :: rest, receipt =>
    if entry.walkError != 0 then {receipt with error := entry.walkError}
    else if entry.name == "." then visit rest receipt
    else if entry.infoError != 0 then {receipt with error := entry.infoError}
    else if !entry.directory && !entry.regular then {receipt with error := 4}
    else if entry.createError != 0 then {receipt with error := entry.createError}
    else
      let name := entry.name ++ if entry.directory then "/" else ""
      let receipt := {receipt with headers := receipt.headers ++ [name]}
      if entry.directory then visit rest receipt
      else
        let receipt := {receipt with opened := receipt.opened ++ [entry.name]}
        if entry.openError != 0 then {receipt with error := entry.openError}
        else
          let receipt := {receipt with closed := receipt.closed ++ [entry.name]}
          if entry.copyError != 0 then {receipt with error := entry.copyError}
          else visit rest receipt

/-- FileInfoHeader is total for the scoped non-panicking FileInfo callbacks;
    the deferred source close has no effect on the returned error. -/
def writerAddFS (entries : List AddFSEntry) : AddFSReceipt :=
  visit entries {}

theorem writerAddFS_rootSkipped (entries : List AddFSEntry) :
    writerAddFS (⟨".", true, false, 0, 9, 9, 9, 9⟩ :: entries) = writerAddFS entries := rfl

end GoLean.Archive.Zip

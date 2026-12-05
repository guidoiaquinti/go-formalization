namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0, src/go/doc/comment/parse.go:143. The marker body returns unit and leaves the projected receiver unchanged.
The Boolean distinguishes zero and populated values, and none is a nil pointer.
Go interface method-set membership is checked separately by the native fixture. -/
def plainText (receiver : Bool) : Unit × Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:148. -/
def italicText (receiver : Bool) : Unit × Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:157. -/
def linkText (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:176. -/
def docLinkText (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:132. -/
def codeBlock (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:41. -/
def headingBlock (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:70. -/
def listBlock (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

/-- Go 1.27.0, src/go/doc/comment/parse.go:122. -/
def paragraphBlock (receiver : Option Bool) : Unit × Option Bool := ((), receiver)

theorem plainText_unchanged (receiver : Bool) :
    plainText receiver = ((), receiver) := rfl

theorem italicText_unchanged (receiver : Bool) :
    italicText receiver = ((), receiver) := rfl

theorem linkText_unchanged (receiver : Option Bool) :
    linkText receiver = ((), receiver) := rfl

theorem docLinkText_unchanged (receiver : Option Bool) :
    docLinkText receiver = ((), receiver) := rfl

theorem codeBlock_unchanged (receiver : Option Bool) :
    codeBlock receiver = ((), receiver) := rfl

theorem headingBlock_unchanged (receiver : Option Bool) :
    headingBlock receiver = ((), receiver) := rfl

theorem listBlock_unchanged (receiver : Option Bool) :
    listBlock receiver = ((), receiver) := rfl

theorem paragraphBlock_unchanged (receiver : Option Bool) :
    paragraphBlock receiver = ((), receiver) := rfl

end GoLean.Go.Doc.Comment

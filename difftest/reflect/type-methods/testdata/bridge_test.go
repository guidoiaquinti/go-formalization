package reflect

import "iter"

func GoLeanRtypeMethods(t Type) iter.Seq[Method] {
	return t.(*rtype).Methods()
}

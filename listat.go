package mypackage

func ListAt(l *NodeL, pos int) *NodeL {
	step := 0
	for l != nil {
		if step == pos {
			return l
		}
		step++
		l = l.Next
	}
	return nil
}

package mypackage

func ListRemoveIf(l *List, data_ref interface{}) {
	var prev *NodeL
	cr := l.Head
	for cr != nil {
		if cr.Data == data_ref {
			if prev != nil {
				prev.Next = cr.Next
				cr = prev
			} else {
				l.Head = cr.Next
			}
		}
		prev = cr
		cr = cr.Next
	}
}

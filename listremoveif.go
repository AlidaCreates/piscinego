package mypackage

func ListRemoveIf(l *List, data_ref interface{}) {
	var prev *NodeL
	cr := l.Head
	for cr != nil {
		if cr.Data == data_ref {
			if prev != nil {
				prev.Next = cr.Next
				return
			} else {
				l.Head = cr.Next
				return
			}
		}
		prev = cr
		cr = cr.Next
	}
}

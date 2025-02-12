package mypackage

func ListRemoveIf(l *List, data_ref interface{}) {
	var prev *NodeL
	cr := l.Head
	for cr != nil {
		if prev != nil {
			if cr.Data == data_ref {
				prev.Next = cr.Next
				return
			}
		} else {
			prev = l.Head
		}
		prev = cr
		cr = cr.Next
	}
}

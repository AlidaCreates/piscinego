package mypackage

func ListReverse(l *List) {
	var prev *NodeL
	var next *NodeL
	cr := l.Head
	for cr != nil {
		next = cr.Next
		cr.Next = prev
		prev = cr
		cr = next
	}
	l.Head = prev
}

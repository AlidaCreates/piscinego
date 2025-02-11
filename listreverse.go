package mypackage

func ListReverse(l *List) {
	if l.Head == nil || l.Head.Next == nil {
		return
	}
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

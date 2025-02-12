package mypackage

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}
	if l.Data > data_ref {
		newNode.Next = l
		return newNode
	}
	node := l
	for node.Next != nil && node.Next.Data < data_ref {
		node = node.Next
	}
	newNode.Next = node.Next
	node.Next = newNode
	return l
}

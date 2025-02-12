package mypackage

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil || l.Next == nil {
		return l
	}
	sorted := false
	for !sorted {
		node := l
		sorted = true
		for node != nil && node.Next != nil {
			if node.Data > node.Next.Data {
				node.Data, node.Next.Data = node.Next.Data, node.Data
				sorted = false
			}
			node = node.Next
		}
	}
	return l
}

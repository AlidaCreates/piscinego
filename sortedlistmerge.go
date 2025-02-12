package mypackage

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	empty := &NodeI{}
	cr := empty
	for n1 != nil && n2 != nil {
		if n1.Data <= n2.Data {
			cr.Next = n1
			n1 = n1.Next
		} else {
			cr.Next = n2
			n2 = n2.Next
		}
		cr = cr.Next
	}
	for n1 != nil {
		cr.Next = n1
		n1 = n1.Next
		cr = cr.Next
	}
	for n2 != nil {
		cr.Next = n2
		n2 = n2.Next
		cr = cr.Next
	}
	return empty.Next
}

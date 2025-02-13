package mypackage

func BTreeApplyByLevel(root *TreeNode, f func(...any) (int, error)) {
	helper([]*TreeNode{root}, f)
}

func helper(nodes []*TreeNode, f func(...any) (int, error)) {
	if len(nodes) == 0 {
		return
	}
	nextlevel := applylevel(nodes, []*TreeNode{}, f)
	helper(nextlevel, f)
}

func applylevel(nodes, nextlevel []*TreeNode, f func(...any) (int, error)) []*TreeNode {
	if len(nodes) == 0 {
		return nextlevel
	}
	if nodes[0] == nil {
		return applylevel(nodes[1:], nextlevel, f)
	}
	f(nodes[0].Data)
	return applylevel(nodes[1:], append(nextlevel, nodes[0].Left, nodes[0].Right), f)
}

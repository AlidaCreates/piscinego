package mypackage

func BTreeMin(root *TreeNode) *TreeNode {
	if root.Left != nil {
		return BTreeMin(root.Left)
	}
	return root
}

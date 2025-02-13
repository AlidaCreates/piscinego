package mypackage

func BTreeMax(root *TreeNode) *TreeNode {
	if root == nil {
		return root
	}
	if root.Right == nil {
		return root
	}
	return BTreeMax(root.Right)
}

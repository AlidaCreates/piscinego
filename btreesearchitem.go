package mypackage

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	left := BTreeSearchItem(root.Left, elem)
	if left != nil {
		return left
	}
	if root.Data == elem {
		return root
	}
	right := BTreeSearchItem(root.Right, elem)
	if right != nil {
		return right
	}
	return nil
}

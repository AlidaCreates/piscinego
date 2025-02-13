package mypackage

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Data == elem {
		return root
	}
	result := BTreeSearchItem(root.Left, elem)
	if result == nil {
		return BTreeSearchItem(root.Right, elem)
	} else {
		return result
	}
}

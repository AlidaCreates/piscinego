package mypackage

func BTreeApplyPostorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	f(root.Data)
	BTreeApplyPostorder(root.Left, f)
	BTreeApplyPostorder(root.Right, f)
}

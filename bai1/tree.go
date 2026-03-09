package bai1

import "fmt"

type Node struct {
	value int
	left  *Node
	right *Node
}

type BinaryTree struct {
	root *Node
	name string
}

func NewBinaryTree(name string) *BinaryTree {
	return &BinaryTree{name: name}
}

func (bt *BinaryTree) Insert(value int) {
	bt.root = insertNode(bt.root, value)
}

func insertNode(node *Node, value int) *Node {
	if node == nil {
		return &Node{value: value}
	}
	if value < node.value {
		node.left = insertNode(node.left, value)
	} else if value > node.value {
		node.right = insertNode(node.right, value)
	}
	return node
}

func (bt *BinaryTree) InorderDesc() []int {
	result := []int{}
	inorderDescTraversal(bt.root, &result)
	return result
}

func inorderDescTraversal(node *Node, result *[]int) {
	if node == nil {
		return
	}
	inorderDescTraversal(node.right, result)
	*result = append(*result, node.value)
	inorderDescTraversal(node.left, result)
}

func (bt *BinaryTree) PrintInorderDesc() {
	result := bt.InorderDesc()
	fmt.Printf("Tree %-8s (DESC): ", bt.name)
	for i, v := range result {
		if i < len(result)-1 {
			fmt.Printf("%d -> ", v)
		} else {
			fmt.Printf("%d", v)
		}
	}
	fmt.Println()
}

func (bt *BinaryTree) GetName() string {
	return bt.name
}

func CompareTrees(trees []*BinaryTree) {
	fmt.Println("\n--- SO SANH 4 NHANH BINARY TREE ---")

	results := make([][]int, len(trees))
	for i, t := range trees {
		results[i] = t.InorderDesc()
	}

	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			treeA := trees[i]
			treeB := trees[j]
			valA := results[i]
			valB := results[j]

			fmt.Printf("\n[%s] vs [%s]:\n", treeA.GetName(), treeB.GetName())

			if isEqual(valA, valB) {
				fmt.Printf("  Ket qua: BANG NHAU\n")
				continue
			}

			onlyInA, onlyInB := diffValues(valA, valB)

			if len(onlyInA) > 0 {
				fmt.Printf("  Chi co trong %s: %v\n", treeA.GetName(), onlyInA)
			}
			if len(onlyInB) > 0 {
				fmt.Printf("  Chi co trong %s: %v\n", treeB.GetName(), onlyInB)
			}

			common := commonValues(valA, valB)
			if len(common) > 0 {
				fmt.Printf("  Gia tri chung: %v\n", common)
			}

			fmt.Printf("  So phan tu: %s=%d | %s=%d\n",
				treeA.GetName(), len(valA), treeB.GetName(), len(valB))
		}
	}
}

func isEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func diffValues(a, b []int) ([]int, []int) {
	setB := make(map[int]bool)
	for _, v := range b {
		setB[v] = true
	}
	setA := make(map[int]bool)
	for _, v := range a {
		setA[v] = true
	}

	onlyInA := []int{}
	for _, v := range a {
		if !setB[v] {
			onlyInA = append(onlyInA, v)
		}
	}
	onlyInB := []int{}
	for _, v := range b {
		if !setA[v] {
			onlyInB = append(onlyInB, v)
		}
	}
	return onlyInA, onlyInB
}

func commonValues(a, b []int) []int {
	setB := make(map[int]bool)
	for _, v := range b {
		setB[v] = true
	}
	common := []int{}
	seen := make(map[int]bool)
	for _, v := range a {
		if setB[v] && !seen[v] {
			common = append(common, v)
			seen[v] = true
		}
	}
	return common
}

func Run() {
	fmt.Println("========================================")
	fmt.Println("   BAI 1: BINARY TREE - INORDER DESC   ")
	fmt.Println("========================================")

	treeA := NewBinaryTree("TreeA")
	for _, v := range []int{50, 30, 70, 20, 40, 60, 80} {
		treeA.Insert(v)
	}

	treeB := NewBinaryTree("TreeB")
	for _, v := range []int{100, 50, 150, 25, 75, 125, 175} {
		treeB.Insert(v)
	}

	treeC := NewBinaryTree("TreeC")
	for _, v := range []int{50, 30, 70, 20, 40, 60, 80} {
		treeC.Insert(v)
	}

	treeD := NewBinaryTree("TreeD")
	for _, v := range []int{90, 45, 135, 20, 60, 100, 200} {
		treeD.Insert(v)
	}

	trees := []*BinaryTree{treeA, treeB, treeC, treeD}

	fmt.Println("\n--- INORDER TRAVERSAL (Right -> Root -> Left = DESC) ---")
	for _, t := range trees {
		t.PrintInorderDesc()
	}

	CompareTrees(trees)
}
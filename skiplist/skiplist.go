package skiplist

import (
	"fmt"
	"math/rand"
)

const (
	MaxLevel = 32
	Prob     = 0.5
)

type Node struct {
	val  int
	next *Node
	down *Node
}

type SkipList struct {
	head  *Node
	level int
}

func NewSkipList() *SkipList {

	return &SkipList{
		head: &Node{
			val:  -1,
			next: nil,
			down: nil,
		},
		level: 1,
	}
}

func (s *SkipList) PrintList() {

	head := s.head
	for i := 0; i < s.level; i++ {
		cur := head
		for cur.next != nil {
			fmt.Print(cur.next.val, " ")
			cur = cur.next
		}
		fmt.Print("\n")
		head = head.down
	}
}

// RandomLevel 获取插入元素的最大层级
func RandomLevel() int {

	level := 1
	for level < MaxLevel && rand.Float64() < Prob {
		level++
	}

	return level
}

func (s *SkipList) Insert(val int) {

	level := RandomLevel()

	if s.level < level {
		for i := s.level; i < level; i++ {
			newHead := &Node{
				val:  -1,
				next: nil,
				down: s.head,
			}
			s.head = newHead
		}
		s.level = level
	}

	cur := s.head
	update := make([]*Node, s.level)

	// 从顶层开始向下遍历
	// 插入时自底向上
	for i := s.level - 1; i >= 0; i-- {
		for cur.next != nil && cur.next.val < val {
			cur = cur.next
		}
		update[i] = cur
		if cur.down != nil {
			cur = cur.down
		}
	}

	down := &Node{}
	for i := 0; i < level; i++ {
		newNode := &Node{
			val:  val,
			next: update[i].next,
			down: down,
		}
		update[i].next = newNode

		// 更新 down 供上一层使用
		down = newNode
	}
}

func (s *SkipList) Search(val int) bool {

	cur := s.head
	for cur != nil {
		for cur.next != nil && cur.next.val < val {
			cur = cur.next
		}

		if cur.next != nil && cur.next.val == val {
			return true
		}

		cur = cur.down
	}
	return false
}

func (s *SkipList) Delete(val int) {

	cur := s.head
	remove := make([]*Node, s.level)
	for i := s.level - 1; i >= 0; i-- {
		for cur.next != nil && cur.next.val < val {
			cur = cur.next
		}
		// 记录每一层待删除节点前驱
		remove[i] = cur
		if cur.down != nil {
			cur = cur.down
		}
	}

	for i := 0; i < s.level; i++ {
		if remove[i].next != nil && remove[i].next.val == val {
			remove[i].next = remove[i].next.next
		}
	}

	// 更新最大层级
	for s.level > 1 && s.head != nil && s.head.next == nil {
		s.head = s.head.down
		s.level--
	}
}

package trie

type Trie struct {
	root *trieNode
}

type trieNode struct {
	passCount int
	next      [26]*trieNode
	end       bool
}

func NewTrie() *Trie {
	return &Trie{
		root: &trieNode{},
	}
}

func (t *Trie) Search(word string) bool {
	node := t.search(word)
	return node != nil && node.end == true
}

func (t *Trie) search(word string) *trieNode {
	node := t.root
	for _, ch := range word {
		next := node.next[ch-'a']
		if next == nil {
			return nil
		}
		node = next
	}
	return node
}

func (t *Trie) StartsWith(prefix string) bool {
	return t.search(prefix) != nil
}

func (t *Trie) Insert(word string) {
	if t.Search(word) {
		return
	}

	node := t.root
	for _, ch := range word {
		if node.next[ch-'a'] == nil {
			node.next[ch-'a'] = &trieNode{}
		}
		node.next[ch-'a'].passCount++
		node = node.next[ch-'a']
	}
	node.end = true
}

func (t *Trie) Delete(word string) bool {
	if !t.Search(word) {
		return false
	}

	node := t.root
	for _, ch := range word {
		next := node.next[ch-'a']
		next.passCount--
		// trie 树这个分支只有这一个 word
		if next.passCount == 0 {
			node.next[ch-'a'] = nil
			return true
		}
		node = next
	}
	// trie 树这个分支不止这一个 word
	node.end = false
	return true
}

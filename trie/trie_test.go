package trie

import "testing"

func TestInsertAndSearchBasic(t *testing.T) {
	tr := NewTrie()
	words := []string{"apple", "app", "apply", "bat", "bath"}
	for _, w := range words {
		tr.Insert(w)
	}
	for _, w := range words {
		if !tr.Search(w) {
			t.Fatalf("expected Search(%q)=true", w)
		}
	}
	neg := []string{"ap", "apps", "bats", "bad"}
	for _, w := range neg {
		if tr.Search(w) {
			t.Fatalf("expected Search(%q)=false", w)
		}
	}
}

func TestStartsWith(t *testing.T) {
	tr := NewTrie()
	tr.Insert("apple")
	tr.Insert("bat")
	if !tr.StartsWith("app") {
		t.Fatalf("expected StartsWith(%q)=true", "app")
	}
	if !tr.StartsWith("b") {
		t.Fatalf("expected StartsWith(%q)=true", "b")
	}
	if tr.StartsWith("cat") {
		t.Fatalf("expected StartsWith(%q)=false", "cat")
	}
}

func TestDeleteLeafWord(t *testing.T) {
	tr := NewTrie()
	tr.Insert("solo")
	if !tr.Delete("solo") {
		t.Fatalf("expected Delete(%q)=true", "solo")
	}
	if tr.Search("solo") {
		t.Fatalf("expected Search(%q)=false after delete", "solo")
	}
	if tr.StartsWith("so") {
		t.Fatalf("expected StartsWith(%q)=false after pruning", "so")
	}
}

func TestDeleteWordThatIsPrefixOfAnother(t *testing.T) {
	tr := NewTrie()
	tr.Insert("app")
	tr.Insert("apple")
	if !tr.Delete("app") {
		t.Fatalf("expected Delete(%q)=true", "app")
	}
	if tr.Search("app") {
		t.Fatalf("expected Search(%q)=false after delete", "app")
	}
	if !tr.Search("apple") {
		t.Fatalf("expected Search(%q)=true remains", "apple")
	}
	if !tr.StartsWith("app") {
		t.Fatalf("expected StartsWith(%q)=true remains", "app")
	}
}

func TestDeleteNonexistent(t *testing.T) {
	tr := NewTrie()
	tr.Insert("apple")
	if tr.Delete("apples") {
		t.Fatalf("expected Delete(%q)=false", "apples")
	}
	if !tr.Search("apple") {
		t.Fatalf("expected original word still present")
	}
}

func TestDuplicateInsertEnsuresNoDoubleCount(t *testing.T) {
	tr := NewTrie()
	word := "alpha"
	tr.Insert(word)
	tr.Insert(word)
	if !tr.Search(word) {
		t.Fatalf("expected Search(%q)=true", word)
	}
	node := tr.root
	for _, ch := range word {
		next := node.next[ch-'a']
		if next == nil {
			t.Fatalf("missing node for %q", string(ch))
		}
		if next.passCount != 1 {
			t.Fatalf("expected passCount=1 at node %q, got %d", string(ch), next.passCount)
		}
		node = next
	}
	if !node.end {
		t.Fatalf("expected end=true at terminal node")
	}
}

func TestDeleteMiddlePathKeepsOtherBranches(t *testing.T) {
	tr := NewTrie()
	tr.Insert("bat")
	tr.Insert("bath")
	tr.Insert("batch")
	if !tr.Delete("bath") {
		t.Fatalf("expected delete success")
	}
	if tr.Search("bath") {
		t.Fatalf("expected bath deleted")
	}
	if !tr.Search("bat") {
		t.Fatalf("expected bat still present")
	}
	if !tr.Search("batch") {
		t.Fatalf("expected batch still present")
	}
	if !tr.StartsWith("bat") {
		t.Fatalf("expected prefix bat still present")
	}
}

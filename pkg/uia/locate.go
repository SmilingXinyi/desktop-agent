package uia

import "fmt"

// AtPath walks sibling indexes from e. An empty path duplicates e.
// The caller must Release the result. Indexes are for the requested view;
// raw and control views number children differently.
func (e *Element) AtPath(view View, path []int) (*Element, error) {
	cur, err := e.Duplicate()
	if err != nil {
		return nil, err
	}
	for step, idx := range path {
		kids, err := cur.Children(view)
		_ = cur.Release()
		if err != nil {
			releaseAll(kids)
			return nil, err
		}
		if idx < 0 || idx >= len(kids) {
			releaseAll(kids)
			return nil, fmt.Errorf("uia: path index %d at step %d (children %d): %w", idx, step, len(kids), ErrNotFound)
		}
		next := kids[idx]
		kids[idx] = nil
		releaseAll(kids)
		cur = next
	}
	return cur, nil
}

// IndexPath returns the sibling-index path from e to target in view.
// An empty path means target is e. The search stops after max nodes
// (defaultDumpCount when max <= 0).
func (e *Element) IndexPath(view View, target *Element, max int) ([]int, error) {
	if e == nil || target == nil {
		return nil, ErrReleased
	}
	if max <= 0 {
		max = defaultDumpCount
	}
	same, err := e.client.Same(e, target)
	if err != nil {
		return nil, err
	}
	if same {
		return []int{}, nil
	}
	var visited int
	path, ok, err := indexPathFrom(e, target, view, max, &visited)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	return path, nil
}

func indexPathFrom(node, target *Element, view View, max int, visited *int) ([]int, bool, error) {
	kids, err := node.Children(view)
	if err != nil {
		return nil, false, err
	}
	defer releaseAll(kids)
	for i, kid := range kids {
		*visited++
		if *visited > max {
			return nil, false, fmt.Errorf("uia: index path exceeded %d nodes", max)
		}
		same, err := node.client.Same(kid, target)
		if err != nil {
			return nil, false, err
		}
		if same {
			return []int{i}, true, nil
		}
		sub, ok, err := indexPathFrom(kid, target, view, max, visited)
		if err != nil {
			return nil, false, err
		}
		if ok {
			return append([]int{i}, sub...), true, nil
		}
	}
	return nil, false, nil
}

// FindRuntimeID walks view from e and returns the element whose runtime id
// equals id. The caller must Release it.
func (e *Element) FindRuntimeID(view View, id []int32, max int) (*Element, error) {
	if e == nil {
		return nil, ErrReleased
	}
	if len(id) == 0 {
		return nil, fmt.Errorf("uia: empty runtime id: %w", ErrNotFound)
	}
	if max <= 0 {
		max = defaultDumpCount
	}
	var visited int
	found, ok, err := findRuntimeID(e, view, id, max, &visited)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}
	return found, nil
}

func findRuntimeID(node *Element, view View, id []int32, max int, visited *int) (*Element, bool, error) {
	*visited++
	if *visited > max {
		return nil, false, fmt.Errorf("uia: runtime id search exceeded %d nodes", max)
	}
	got, err := node.RuntimeID()
	if hard(err) {
		return nil, false, err
	}
	if err == nil && equalRuntimeID(got, id) {
		dup, err := node.Duplicate()
		if err != nil {
			return nil, false, err
		}
		return dup, true, nil
	}
	kids, err := node.Children(view)
	if err != nil {
		return nil, false, err
	}
	for _, kid := range kids {
		found, ok, err := findRuntimeID(kid, view, id, max, visited)
		if err != nil || ok {
			releaseAll(kids)
			return found, ok, err
		}
	}
	releaseAll(kids)
	return nil, false, nil
}

func equalRuntimeID(a, b []int32) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
